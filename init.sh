#!/bin/bash
set -e

export PATH=$PATH:$(go env GOPATH)/bin

echo "Initializing application..."

# List of all local modules
all_modules=$(find . -name "go.mod" -exec dirname {} \;)

echo "Ensuring local replaces in go.mod files..."

for w_dir in widgets/*; do
  if [ -d "$w_dir" ] && [ -f "$w_dir/go.mod" ]; then
    pkg=$(basename "$w_dir")
    # Replace in core
    if ! grep -q "replace github.com/ancarvalho/widgets/$pkg" core/go.mod; then
      echo "replace github.com/ancarvalho/widgets/$pkg => ../widgets/$pkg" >> core/go.mod
    fi
    # Replace in widgets/all (if not self)
    if [ "$pkg" != "all" ]; then
      if ! grep -q "replace github.com/ancarvalho/widgets/$pkg" widgets/all/go.mod; then
        echo "replace github.com/ancarvalho/widgets/$pkg => ../$pkg" >> widgets/all/go.mod
      fi
    fi
  fi
done

if command -v templ &> /dev/null; then
  echo "Generating templ files..."
  templ generate
else
  echo "Warning: 'templ' command not found. Attempting to install..."
  go install github.com/a-h/templ/cmd/templ@latest
  templ generate
fi



echo "Generating Widget Registry..."
go run codegen/generate_registry.go

echo "Ensuring persistence stubs for compilation..."
# Clean up existing generated files that might be broken and prevent the generator from running
find widgets -name "generated_persistence.go" -delete

for w_dir in widgets/*; do
  if [ -d "$w_dir" ] && [ -f "$w_dir/go.mod" ] && [ "$(basename "$w_dir")" != "all" ]; then
    pkg=$(basename "$w_dir")
    # Sanitize package name (no hyphens)
    safe_pkg=$(echo "$pkg" | tr '-' '_')
    target="$w_dir/generated_persistence.go"
    if [ ! -f "$target" ]; then
      echo "Creating stub for $pkg..."
      
      # Robustly find primary service file
      service_file=""
      for f in $w_dir/*.go; do
        if [[ "$f" == *"_templ.go" ]] || [[ "$f" == *"generated_"* ]] || [[ "$f" == *"models.go" ]] || [[ "$f" == *"fetch.go" ]]; then
          continue
        fi
        if [[ "$f" == *"_service.go" ]] || [[ "$f" == *"$pkg.go" ]] || [[ "$f" == *"service"* ]]; then
          service_file="$f"
          break
        fi
      done

      # Try to extract actual names from service file
      service_name=""
      data_name=""
      if [ -n "$service_file" ] && [ -f "$service_file" ]; then
        service_name=$(grep -oE "type [A-Za-z0-9]+Service struct" "$service_file" | head -n 1 | awk '{print $2}')
        data_name=$(grep -oE "reflect.TypeOf\([A-Za-z0-9]+\{\}\)" "$service_file" | head -n 1 | sed -E 's/reflect.TypeOf\(([A-Za-z0-9]+)\{\}\)/\1/')
      fi

      # Fallback to calculated pascal name if extraction failed
      if [ -z "$service_name" ]; then
        pascal_name=$(echo "$pkg" | sed -E 's/[-_]/ /g' | awk '{for(i=1;i<=NF;i++)sub(/./,toupper(substr($i,1,1)),$i)}1' | sed 's/ //g')
        service_name="${pascal_name}Service"
        data_name="${pascal_name}Data"
      fi
      
      cat <<EOF > "$target"
package $safe_pkg
import (
	"context"
	"feed_dashboard/models"
)
EOF
      if ! grep -q "func (s \*${service_name}) GetSQLQueries()" "$service_file" 2>/dev/null; then
        echo "func (s *${service_name}) GetSQLQueries() models.WidgetSQLQueries { return models.WidgetSQLQueries{} }" >> "$target"
      fi
      if ! grep -q "func (s \*${service_name}) Export()" "$service_file" 2>/dev/null; then
        echo "func (s *${service_name}) Export() ([]byte, error) { return nil, nil }" >> "$target"
      fi
      if ! grep -q "func (s \*${service_name}) Import(" "$service_file" 2>/dev/null; then
        echo "func (s *${service_name}) Import(data []byte) error { return nil }" >> "$target"
      fi
      if ! grep -q "func (s \*${service_name}) GetData()" "$service_file" 2>/dev/null; then
        echo "func (s *${service_name}) GetData() any { return nil }" >> "$target"
      fi
      if ! grep -q "func (s \*${service_name}) DeleteData(" "$service_file" 2>/dev/null; then
        echo "func (s *${service_name}) DeleteData(ctx context.Context) error { return nil }" >> "$target"
      fi

      if ! grep -q "// NO_GENERATE_STORAGE" "$service_file" 2>/dev/null; then
        echo "func (s *${service_name}) EnsureStorage(ctx context.Context) error { return nil }" >> "$target"
      fi
      if ! grep -q "// NO_GENERATE_APPLY_CONFIG" "$service_file" 2>/dev/null; then
        echo "func (s *${service_name}) ApplySpecificConfig(ctx context.Context, formData map[string]string) error { return nil }" >> "$target"
      fi

      if [ ! -z "$data_name" ]; then
        cat <<EOF >> "$target"
func (d *${data_name}) Save(ctx context.Context, store models.DBExecutor, id string) error { return nil }
func (d *${data_name}) Load(ctx context.Context, store models.DBExecutor, id string) error { return nil }
func (d *${data_name}) Scan(row interface { Scan(dest ...any) error }) error { return nil }
func (d *${data_name}) GetScanDestinations() ([]interface{}, func() error) { return nil, nil }
func (d *${data_name}) EnsureTable(ctx context.Context, store models.DBExecutor) error { return nil }
func (d *${data_name}) DeleteAll(ctx context.Context, store models.DBExecutor) error { return nil }
func (d *${data_name}) GetAll(ctx context.Context, store models.DBExecutor) ([]models.SpecificDataExport, error) { return nil, nil }
func (d *${data_name}) RestoreAll(ctx context.Context, store models.DBExecutor, exports []models.SpecificDataExport) error { return nil }
EOF
      fi
    fi
  fi
done

echo "Generating Forms code..."
go run codegen/generate_forms.go

echo "Generating SQL code..."
go run codegen/generate_sql.go

echo "Consolidating and hashing assets..."
go run codegen/build.go

echo "Syncing workspace..."
go work sync

echo "Generating Templates..."
templ generate

echo "Running go mod tidy in all modules..."

for dir in $all_modules; do
  echo "Tidying $dir..."
  (cd "$dir" && go mod tidy) || echo "Warning: go mod tidy failed in $dir"
done

# Final cleanup of go.mod files (remove excessive empty lines only)

echo "Cleaning up formatting in go.mod files..."
for m_dir in $all_modules; do
  if [ -f "$m_dir/go.mod" ]; then
    awk 'NF {print $0}' "$m_dir/go.mod" > "$m_dir/go.mod.tmp" && mv "$m_dir/go.mod.tmp" "$m_dir/go.mod"
  fi
done

echo "Initialization complete!"
