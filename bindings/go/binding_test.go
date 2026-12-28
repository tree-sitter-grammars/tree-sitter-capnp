package tree_sitter_capnp_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_capnp "github.com/tree-sitter-grammars/tree-sitter-capnp/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_capnp.Language())
	if language == nil {
		t.Errorf("Error loading Cap'n Proto grammar")
	}
}
