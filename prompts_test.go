package clime

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestRawPromptRedraw(t *testing.T) {
	config := SelectConfig{Label: "Pick", Options: []string{"one", "two"}}
	for name, draw := range map[string]func(){
		"select": func() { refreshSelectDisplay(config, 1) },
		"multi":  func() { refreshMultiSelectDisplay(config, 1, nil) },
		"suggestions": func() {
			showSuggestions([]AutoCompleteResult{{Value: "one"}, {Value: "two"}}, 1, "Pick: o")
			clearAutoCompleteSuggestions(2)
		},
	} {
		t.Run(name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			prev := os.Stdout
			os.Stdout = w
			defer func() { os.Stdout = prev }()
			draw()
			w.Close()
			b, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			out := string(b)
			if strings.Contains(strings.ReplaceAll(out, "\r\n", ""), "\n") {
				t.Errorf("line feed without carriage return in raw mode: %q", out)
			}
			if name == "suggestions" && (!strings.Contains(out, "\rPick: o") || strings.Contains(out, "\033[999C")) {
				t.Errorf("cursor not restored to the input: %q", out)
			}
		})
	}
}
