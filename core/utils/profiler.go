package utils

import (
	"bufio"
	"bytes"
	"runtime/pprof"
	"strings"
)

// GetGoroutineBreakdown returns a map of FunctionName -> Count of goroutines running that function.
func GetGoroutineBreakdown() map[string]int {
	p := pprof.Lookup("goroutine")
	if p == nil {
		return nil
	}

	// debug=1 gives a list of goroutines with their current function (not full stack)
	// format: "goroutine profile: total 123\n10 @ 0x40e... 0x40e... ...\n# ...\n"
	// Wait, debug=1 output is human readable but harder to parse robustly than debug=2 (full stack).
	// But debug=2 is too big.
	// Actually, p.WriteTo text format is:
	// Count1 @ PC1 PC2 ...
	// Count2 @ PC3 PC4 ...
	//
	// We can use runtime.Stack to get all stacks and parse.
	// Or simply loop through what we know.
	//
	// Let's try parsing the textual output of p.WriteTo(w, 1).
	// It generally looks like:
	// 5 @ 0x...
	// #\t0x...\tpackage/func+0x..
	// #\t0x...\tpackage/func+0x..
	
	var buf bytes.Buffer
	if err := p.WriteTo(&buf, 1); err != nil {
		return nil
	}

	breakdown := make(map[string]int)
	scanner := bufio.NewScanner(&buf)
	
	// Skip first line "goroutine profile: total X"
	scanner.Scan()

	var currentCount int = 0
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Line starting with digit is the count header group
		// "1 @ 0x123 0x456"
		if len(line) > 0 && line[0] >= '0' && line[0] <= '9' {
			parts := strings.Fields(line)
			if len(parts) > 0 {
				// Parse count
				// "1" -> 1
				// "10" -> 10
				fmtCount := parts[0]
				var n int
				// simple parse
				for _, ch := range fmtCount {
					if ch < '0' || ch > '9' {
						break
					}
					n = n*10 + int(ch-'0')
				}
				currentCount = n
			}
			continue
		}

		// Line starting with # is stack frame info
		// "#\t0x465306\truntime.gopark+0xd6\t/usr/local/go/src/runtime/proc.go:398"
		if strings.HasPrefix(line, "#") {
			// Extract function name. It's usually the 3rd field.
			fields := strings.Fields(line)
			if len(fields) >= 4 {
				funcName := fields[3] // runtime.gopark+0xd6
				
				// Clean up +0x...
				if idx := strings.LastIndex(funcName, "+"); idx != -1 {
					funcName = funcName[:idx]
				}
				
				// We only care about the top-level (or bottom-level?) function identifying the goroutine type.
				// The profile lists the stack. The *last* one listed for a block is usually the entry point?
				// Actually debug=1 usually lists the current executing function first.
				// But we want to group by "what is this goroutine?".
				// Usually the entry point (created by) is more descriptive for "Worker", "Ticker".
				// But pprof debug=1 shows current stack.
				// Let's just key by the *first* function in the stack trace (what it's currently doing)
				// OR we can aggregate.
				
				// Let's use the first function shown for the group as the key.
				// But often that's "runtime.gopark". That's useless.
				// We want the function that *called* it, or the package.
				// Let's try to find the first function that is NOT "runtime."
				
				if strings.HasPrefix(funcName, "runtime.") || strings.HasPrefix(funcName, "internal/") {
					// Keep looking in subsequent lines for this group?
					// The scanner logic gets complex because we need to stick to the 'currentCount'.
					// Let's just store the first non-runtime function we find for this block.
					// But we are iterating lines.
					// We need to know if we already assigned 'currentCount' to a function for this block.
					
					// Simplified: Just take the line. If it's runtime, wait for next.
					// But we need to track if we are in a block.
					continue
				}
				
				// Found a non-runtime function. Attribute count to it.
				// NOTE: This counts same goroutine group multiple times if multiple non-runtime frames exist?
				// No, pprof prints the stack. We want to attribute 'currentCount' to the "Identity" of the goroutine.
				// Let's accept the *first* non-runtime function as the identity.
				
				// We need a state: "Have we identified this block?"
				// Since we process line by line, this is hard.
				// Let's change approach: Read the whole block.
				// But separating blocks is hard (empty lines).
				
				breakdown[funcName] += currentCount
				// Hack: set currentCount to 0 so we don't count deeper frames for the same goroutine set?
				// Yes, otherwise we count stack depth.
				currentCount = 0
			}
		}
	}

	return breakdown
}
