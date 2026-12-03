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
	if literal.IsStringLiteral() {
		t.Errorf("Expected a template literal with a substitution not to be a string literal")
	}
	if !literal.IsStringy() {
		t.Errorf("Expected a template literal with a substitution to be stringy")
	}
	if literal.RawString() != "/api/${id}/items" {
		t.Errorf("Expected RawString to keep the substitution; got %s", literal.RawString())
	}
	if literal.CollapsedString() != "/api/EXPR/items" {
		t.Errorf("Expected CollapsedString /api/EXPR/items; got %s", literal.CollapsedString())
	}
}

func TestTemplateLiteralAsObjectValue(t *testing.T) {
	js := []byte("x({plain: `POST`, dynamic: `${verb}`, name: `${prefix}Get`})")
	tree, _ := sitter.NewParser(language).Parse(js)

	var node *Node
	NewNode(tree.RootNode(), js).Query("(object) @matches", func(n *Node) {
		node = n
	})
	obj := node.AsObject()

	if got := obj.GetString("plain", "GET"); got != "POST" {
		t.Errorf("Expected a template literal without substitutions to be read as POST; got %s", got)
	}
	if got := obj.GetString("dynamic", "GET"); got != "GET" {
		t.Errorf("Expected the default for a template literal with a substitution; got %s", got)
	}
	if got := obj.GetStringI("NAME", "fallback"); got != "fallback" {
		t.Errorf("Expected the default for a template literal with a substitution; got %s", got)
	}
	if got := node.AsMap()["dynamic"]; got != "`${verb}`" {
		t.Errorf("Expected AsMap to keep the source of a non-constant value; got %v", got)
	}
}

func TestDequoteRemovesOnePair(t *testing.T) {
	cases := []struct{ in, expected string }{
		{`"foo"`, `foo`},
		{"`foo`", `foo`},
		{`"it's'"`, `it's'`},
		{`"foo\""`, `foo\"`},
		{`/api/search?q='foo'`, `/api/search?q='foo'`},
		{`"`, `"`},
		{``, ``},
	}
	for _, c := range cases {
		if got := dequote(c.in); got != c.expected {
			t.Errorf("want %s for dequote(%s); have %s", c.expected, c.in, got)
		}
	}
}
