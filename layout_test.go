package biteship

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

// the sections of a resource file, in the order they have to appear
var crudSections = []string{"Create", "Read", "Update", "Delete"}

// which section a name belongs to, going by the verb it starts with
var crudVerbs = map[string]string{
	"Create":  "Create",
	"Get":     "Read",
	"Search":  "Read",
	"Update":  "Update",
	"Confirm": "Update",
	"Delete":  "Delete",
	"Cancel":  "Delete",
}

// sectionOf returns the section a name's verb puts it in, or "" when it doesn't start with
// a verb. The verb has to be a whole word: CancelOrder yes, CancellationReason no.
func sectionOf(name string) string {
	for verb, section := range crudVerbs {
		rest, ok := strings.CutPrefix(name, verb)
		if ok && rest != "" && unicode.IsUpper(rune(rest[0])) {
			return section
		}
	}
	return ""
}

// Keeps every resource file readable the same way: a "// --- Create ---" style marker opens
// each section, sections come in CRUD order, and a method or a type named after an
// operation (CreateOrder, GetOrderResponse) sits under the section its verb belongs to.
func TestResourceFilesFollowCRUDSections(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}

		t.Run(file, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}

			// where each section starts
			type marker struct {
				section string
				pos     token.Pos
			}
			var markers []marker
			for _, group := range f.Comments {
				for _, c := range group.List {
					text, ok := strings.CutPrefix(c.Text, "// --- ")
					if !ok {
						continue
					}
					markers = append(markers, marker{strings.TrimSuffix(text, " ---"), c.Pos()})
				}
			}

			order := map[string]int{}
			for i, s := range crudSections {
				order[s] = i
			}
			for i, m := range markers {
				if _, known := order[m.section]; !known {
					t.Errorf("%s: unknown section %q, want one of %v", fset.Position(m.pos), m.section, crudSections)
					continue
				}
				if i > 0 && order[m.section] <= order[markers[i-1].section] {
					t.Errorf("%s: section %s comes after %s, want the order %v with each at most once", fset.Position(m.pos), m.section, markers[i-1].section, crudSections)
				}
			}

			sectionAt := func(pos token.Pos) string {
				current := ""
				for _, m := range markers {
					if m.pos < pos {
						current = m.section
					}
				}
				return current
			}
			check := func(kind, name string, pos token.Pos) {
				want := sectionOf(name)
				if want == "" {
					return
				}
				if got := sectionAt(pos); got != want {
					if got == "" {
						got = "no section"
					}
					t.Errorf("%s: %s %s is under %s, want it under // --- %s ---", fset.Position(pos), kind, name, got, want)
				}
			}

			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if !d.Name.IsExported() || !isClientMethod(d) {
						continue
					}
					if sectionOf(d.Name.Name) == "" {
						t.Errorf("%s: method %s doesn't start with a known verb, add the verb to crudVerbs if it's a new one", fset.Position(d.Pos()), d.Name.Name)
						continue
					}
					check("method", d.Name.Name, d.Pos())
				case *ast.GenDecl:
					if d.Tok != token.TYPE {
						continue
					}
					for _, spec := range d.Specs {
						ts := spec.(*ast.TypeSpec)
						check("type", ts.Name.Name, ts.Pos())
					}
				}
			}
		})
	}
}

// isClientMethod reports whether d is declared on *Client.
func isClientMethod(d *ast.FuncDecl) bool {
	if d.Recv == nil || len(d.Recv.List) != 1 {
		return false
	}
	star, ok := d.Recv.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	ident, ok := star.X.(*ast.Ident)
	return ok && ident.Name == "Client"
}

func TestSectionOf(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"CreateOrder", "Create"},
		{"CreateBulkShippingLabelRequest", "Create"},
		{"GetOrder", "Read"},
		{"GetRatesByPostalCodeRequest", "Read"},
		{"SearchAreas", "Read"},
		{"UpdateLocation", "Update"},
		{"ConfirmDraftOrder", "Update"},
		{"DeleteLocationResponse", "Delete"},
		{"CancelOrder", "Delete"},
		// not verbs, just words that start like one
		{"CancellationReason", ""},
		{"Order", ""},
		{"Get", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sectionOf(tt.name); got != tt.want {
				t.Errorf("sectionOf(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}
