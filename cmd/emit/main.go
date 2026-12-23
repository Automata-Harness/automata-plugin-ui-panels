// Command emit prints the bundled design system document as JSON.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/Automata-Harness/automata-plugin-ui-panels/design"
)

func main() {
	doc := design.Default().Document()
	doc["applied"] = map[string]any{"style": design.Default().DefaultStyle, "theme": design.Default().DefaultTheme}
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(encoded))
}
