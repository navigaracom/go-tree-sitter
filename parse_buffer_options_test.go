package tree_sitter_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	. "github.com/tree-sitter/go-tree-sitter"
)

func TestParseBufferWithOptionsMatchesParse(t *testing.T) {
	parser := NewParser()
	defer parser.Close()
	parser.SetLanguage(getLanguage("c"))

	inputs := map[string]string{
		"empty":     "",
		"typical":   "int main(void) { return f(1, \"x\"); }\n",
		"invalid":   "int f( { return ; } } TRACE(x) puts(\"C:/a/*.log\");\n/* open",
		"multibyte": "char *s = \"žluťoučký kůň 🐎\";\n",
		"nul":       "int a;\x00int b;\n",
		"large":     strings.Repeat("static int g(int x) { return x * 2 + h(x); }\n", 5000),
	}
	for name, src := range inputs {
		t.Run(name, func(t *testing.T) {
			want := parser.Parse([]byte(src), nil)
			defer want.Close()
			got := parser.ParseBufferWithOptions([]byte(src), nil, &ParseOptions{
				ProgressCallback: func(ParseState) bool { return false },
			})
			defer got.Close()
			assert.Equal(t, want.RootNode().ToSexp(), got.RootNode().ToSexp())
			assert.Equal(t, want.RootNode().EndByte(), got.RootNode().EndByte())
			assert.Equal(t, want.RootNode().EndPosition(), got.RootNode().EndPosition())

			noOpts := parser.ParseBufferWithOptions([]byte(src), nil, nil)
			defer noOpts.Close()
			assert.Equal(t, want.RootNode().ToSexp(), noOpts.RootNode().ToSexp())
		})
	}
}

func TestParseBufferWithOptionsHaltsOnProgressCallback(t *testing.T) {
	parser := NewParser()
	defer parser.Close()
	parser.SetLanguage(getLanguage("c"))

	src := []byte(strings.Repeat("int f(void) { return 1; }\n", 10000))
	calls := 0
	tree := parser.ParseBufferWithOptions(src, nil, &ParseOptions{
		ProgressCallback: func(ParseState) bool { calls++; return true },
	})
	assert.Nil(t, tree)
	assert.Positive(t, calls)
}

func TestParseBufferWithOptionsTreeOutlivesBuffer(t *testing.T) {
	parser := NewParser()
	defer parser.Close()
	parser.SetLanguage(getLanguage("c"))

	src := []byte("int a = 1; int b = 2;\n")
	tree := parser.ParseBufferWithOptions(src, nil, nil)
	defer tree.Close()
	want := tree.RootNode().ToSexp()
	for i := range src {
		src[i] = 'x'
	}
	assert.Equal(t, want, tree.RootNode().ToSexp())
}
