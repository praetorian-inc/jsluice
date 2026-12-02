package jsluice

import (
	"strconv"
	"testing"

	sitter "github.com/odvcencio/gotreesitter"
)

func TestCollapsedString(t *testing.T) {
	cases := []struct {
		JS       []byte
		Expected string
	}{
		{[]byte(`"./login.php?redirect="+url`), "./login.php?redirect=EXPR"},
		{[]byte(`'/path/'+['one', 'two', 'three'].join('/')`), "/path/EXPR"},
		{[]byte(`someVar`), "EXPR"},
	}

	parser := sitter.NewParser(language)

	for i, c := range cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			tree, _ := parser.Parse(c.JS)
			root := NewNode(tree.RootNode(), c.JS)

			// Example tree:
			//   program
			//     expression_statement
			//       binary_expression
			//         left: string ("./login.php?redirect=")
			//         right: identifier (url)
			//
			// We want the binary_expression to pass to CollapsedString, which is
			// the first Named Child of the first Named Child of the root node.
			actual := root.NamedChild(0).NamedChild(0).CollapsedString()

			if actual != c.Expected {
				t.Errorf("want %s for CollapsedString(%s), have: %s", c.Expected, c.JS, actual)
			}
		})
	}
}

func TestTemplateLiteralKeepsItsNodeType(t *testing.T) {
	js := []byte("x(`/api/${id}/items`)")
	tree, _ := sitter.NewParser(language).Parse(js)

	var literal *Node
	NewNode(tree.RootNode(), js).Query("(template_string) @matches", func(n *Node) {
		literal = n
	})

	if literal.Type() != "template_string" {
		t.Errorf("Expected type template_string; got %s", literal.Type())
	}
	if !literal.IsStringLiteral() {
		t.Errorf("Expected a template literal to be a string literal")
	}
	if literal.RawString() != "/api/${id}/items" {
		t.Errorf("Expected RawString to keep the substitution; got %s", literal.RawString())
	}
	if literal.CollapsedString() != "/api/EXPR/items" {
		t.Errorf("Expected CollapsedString /api/EXPR/items; got %s", literal.CollapsedString())
	}
}
