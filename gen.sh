#!/usr/bin/env bash
set -euo pipefail

if [ $# -lt 1 ]; then
  echo "Usage:"
  echo "  $0 <widget-name>          # Create a new widget boilerplate"
  echo "  $0 clone <repo-url>       # Clone an existing widget from a repository"
  exit 1
fi

if [ "$1" == "clone" ]; then
    if [ $# -lt 2 ]; then
        echo "Usage: $0 clone <repo-url>"
        exit 1
    fi
    REPO_URL="$2"
    TEMP_CLONE_DIR="tmp/clone_$(date +%s)"
    
    echo "Cloning widget from $REPO_URL..."
    git clone --depth 1 "$REPO_URL" "$TEMP_CLONE_DIR"
    
    # Identify widget name from go.mod
    if [ ! -f "$TEMP_CLONE_DIR/go.mod" ]; then
        echo "Error: Cloned repository does not contain a go.mod file. Not a valid widget."
        rm -rf "$TEMP_CLONE_DIR"
        exit 1
    fi
    
    WIDGET_MOD_NAME=$(grep "^module" "$TEMP_CLONE_DIR/go.mod" | awk '{print $2}')
    WIDGET_NAME=$(basename "$WIDGET_MOD_NAME")
    WIDGET_PATH="widgets/$WIDGET_NAME"
    
    if [ -d "$WIDGET_PATH" ]; then
        echo "Error: Widget '$WIDGET_NAME' already exists in $WIDGET_PATH."
        rm -rf "$TEMP_CLONE_DIR"
        exit 1
    fi
    
    echo "Importing widget '$WIDGET_NAME'..."
    mkdir -p "widgets"
    mv "$TEMP_CLONE_DIR" "$WIDGET_PATH"
    rm -rf "$WIDGET_PATH/.git" # Remove origin git history
    
    echo "Running compatibility checks..."
    # 1. Check for required files
    MISSING_FILES=0
    [ ! -f "$WIDGET_PATH/${WIDGET_NAME}_service.go" ] && echo "Warning: Missing service file" && MISSING_FILES=$((MISSING_FILES+1))
    [ ! -f "$WIDGET_PATH/models.go" ] && echo "Warning: Missing models file" && MISSING_FILES=$((MISSING_FILES+1))
    
    # 2. Try to build it
    echo "Attempting to build widget..."
    if ! go build -o /dev/null "./$WIDGET_PATH/..." ; then
        echo "Error: Widget failed to build. Please check for compatibility issues."
    else
        echo "Build check passed!"
    fi

    # Register
    if [ -f go.work ]; then
        if ! grep -q "$WIDGET_PATH" go.work; then
            sed -i "/use (/a \\\t./$WIDGET_PATH" go.work
            echo "Added ./$WIDGET_PATH to go.work"
        fi
    fi
    
    ./init.sh
    echo "Widget '$WIDGET_NAME' successfully imported and registered."
    exit 0
fi

WIDGET_NAME="$1"
WIDGET_PATH="widgets/$WIDGET_NAME"
MOD_PATH="github.com/ancarvalho/widgets/$WIDGET_NAME"

if [ -d "$WIDGET_PATH" ]; then
    echo "Error: Widget '$WIDGET_NAME' already exists in $WIDGET_PATH."
    exit 1
fi

# Convert widget-name to PascalCase (e.g., rss-feed -> RssFeed)
# First replace - and _ with spaces, then capitalize first letter of each word, then remove spaces.
WIDGET_NAME_PASCAL=$(echo "$WIDGET_NAME" | sed -E 's/[-_]/ /g' | awk '{for(i=1;i<=NF;i++)sub(/./,toupper(substr($i,1,1)),$i)}1' | sed 's/ //g')

# Sanitize package name (no hyphens)
PKG_NAME=$(echo "$WIDGET_NAME" | tr '-' '_')

echo "Creating widget directory structure: $WIDGET_PATH"
mkdir -p "$WIDGET_PATH/static"

# Initialize go.mod
cd "$WIDGET_PATH"
if [ ! -f go.mod ]; then
    go mod init "$MOD_PATH"
fi

# Create boilerplate models.go
cat <<EOF > models.go
package $PKG_NAME

import "time"

type ${WIDGET_NAME_PASCAL}Data struct {
	LastFetchedAt time.Time \`json:"last_fetched_at" db:"last_fetched_at"\`
	FetchError    string    \`json:"fetch_error,omitempty" db:"fetch_error"\`
	Counter       int       \`json:"counter" db:"counter"\`
}
EOF

# Create boilerplate templ file
cat <<EOF > ${WIDGET_NAME}.templ
package $PKG_NAME

import (
	"fmt"
)

templ ${WIDGET_NAME_PASCAL}WidgetTemplate(widgetID string, data ${WIDGET_NAME_PASCAL}Data) {
	<div id={ "widget-content-" + widgetID } class="widget-actual-content">
		<div class="p-4 text-centered">
			<h2 class="text-xl font-bold">${WIDGET_NAME_PASCAL} Widget</h2>
			<p class="text-sm opacity-70">Generated at { data.LastFetchedAt.Format("15:04:05") }</p>
			<div class="mt-4">
				<p class="text-lg">Counter: { fmt.Sprint(data.Counter) }</p>
				<div class="flex flex-wrap justify-center gap-2 mt-2">
					<button 
						class="btn btn-primary btn-sm"
						hx-post={ fmt.Sprintf("/widgets/%s/interact/increment", widgetID) }
						hx-swap="none"
					>
						Increment
					</button>
					<button 
						class="btn btn-secondary btn-sm"
						hx-post={ fmt.Sprintf("/widgets/%s/interact/notify", widgetID) }
						hx-swap="none"
					>
						Test Notification
					</button>
				</div>
			</div>
		</div>
	</div>
}
EOF

# Create boilerplate service.go
cat <<EOF > ${WIDGET_NAME}_service.go
package $PKG_NAME

import (
	"context"
	"feed_dashboard/models"
	"feed_dashboard/services/base_actor"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const ${WIDGET_NAME_PASCAL}TypeString = "${WIDGET_NAME}_widget"

var ${WIDGET_NAME_PASCAL}Meta = models.WidgetServiceMeta{
	TypeString:            ${WIDGET_NAME_PASCAL}TypeString,
	DisplayName:           "${WIDGET_NAME_PASCAL}",
	Description:           "A brand new $WIDGET_NAME widget.",
	DataType:              reflect.TypeOf(${WIDGET_NAME_PASCAL}Data{}),
	ServiceFactory:        func() models.WidgetActor { return &${WIDGET_NAME_PASCAL}Service{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 15 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "component",
}

func init() {
	models.RegisterWidgetType(${WIDGET_NAME_PASCAL}Meta)
}

type ${WIDGET_NAME_PASCAL}Service struct {
	base_actor.BaseActor
	Data   ${WIDGET_NAME_PASCAL}Data
}

func (s *${WIDGET_NAME_PASCAL}Service) GetMeta() models.WidgetServiceMeta {
	return ${WIDGET_NAME_PASCAL}Meta
}

func (s *${WIDGET_NAME_PASCAL}Service) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.refresh, config, ${WIDGET_NAME_PASCAL}Meta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(${WIDGET_NAME_PASCAL}Data)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt.UTC().Unix())
	}
	return nil
}

func (s *${WIDGET_NAME_PASCAL}Service) Render(ctx context.Context, dataAny any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if d, ok := dataAny.(${WIDGET_NAME_PASCAL}Data); ok {
		renderData = d
	}
	return ${WIDGET_NAME_PASCAL}WidgetTemplate(s.Config.ID, renderData), nil
}

func (s *${WIDGET_NAME_PASCAL}Service) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

func (s *${WIDGET_NAME_PASCAL}Service) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().Msg("Refreshing data")
	
	s.Data.LastFetchedAt = time.Now().UTC()
	s.Data.FetchError = ""

	// TODO: Implement your data fetching logic here
	// s.Data.Counter++

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func (s *${WIDGET_NAME_PASCAL}Service) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	s.Logger.Debug().Str("action", payload.Action).Msg("Processing interaction")

	switch payload.Action {
	case "increment":
		s.Data.Counter++
		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, fmt.Errorf("failed to save data after interaction: %w", err)
		}
		
		// Push update to UI
		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)
		
		return &models.InteractionResponse{
			ToastMessage: "Counter incremented!",
		}, nil

	case "notify":
		s.Notify(models.Notification{
			Title:     "Test Notification",
			Message:   fmt.Sprintf("This is a test notification from %s widget!", s.Config.Name),
			Severity:  "info",
		})
		return &models.InteractionResponse{
			ToastMessage: "Notification sent!",
		}, nil
	}

	return s.BaseActor.ProcessInteraction(ctx, payload)
}

func getInitialData() any {
	return ${WIDGET_NAME_PASCAL}Data{}
}

func getConfigurationFields(dataAny any) []models.FormField {
	return []models.FormField{}
}

var _ models.WidgetActor = (*${WIDGET_NAME_PASCAL}Service)(nil)
EOF

# Create empty CSS and JS placeholders
touch static/${WIDGET_NAME}.css
touch static/${WIDGET_NAME}.js

cd - >/dev/null

# Add to go.work if missing (init.sh will handle registry and tidy)
if [ -f go.work ]; then
    if ! grep -q "$WIDGET_PATH" go.work; then
        sed -i "/use (/a \\\t./$WIDGET_PATH" go.work
        echo "Added ./$WIDGET_PATH to go.work"
    fi
fi

echo "Widget '$WIDGET_NAME' directory and boilerplate created."
echo "Running ./init.sh to register and initialize..."
./init.sh
