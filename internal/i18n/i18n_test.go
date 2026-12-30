package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	reVerb = regexp.MustCompile(`%[-+#]?[\d.]*[sdqvw]`)
	reCall = regexp.MustCompile(`\bt(?:\(| )(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\$]|\\.)*)")`)
	reWord = regexp.MustCompile(`\pL{2}`)
)

// key turns a Go format string into the form used in the JSON files.
func key(s string) string {
	n := 0
	return strings.TrimSpace(reVerb.ReplaceAllStringFunc(s, func(string) string { n++; return "{" + strconv.Itoa(n-1) + "}" }))
}

// messages finds the text of every call that produces a message for people.
func messages(t *testing.T) map[string]string {
	out := map[string]string{}
	calls := []string{"errors.New", "fmt.Errorf", "say", "sayln", "ask", "yes", "i18n.T"}
	for _, root := range []string{"../../internal", "../../cmd"} {
		filepath.WalkDir(root, func(p string, _ fs.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, p, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok || len(c.Args) == 0 {
					return true
				}
				name := ""
				switch f := c.Fun.(type) {
				case *ast.Ident:
					name = f.Name
				case *ast.SelectorExpr:
					if x, ok := f.X.(*ast.Ident); ok {
						name = x.Name + "." + f.Sel.Name
					}
				}
				if l, ok := c.Args[0].(*ast.BasicLit); ok && l.Kind == token.STRING && slices.Contains(calls, name) {
					s, _ := strconv.Unquote(l.Value)
					if reWord.MatchString(reVerb.ReplaceAllString(s, "")) {
						out[key(s)] = fset.Position(l.Pos()).String()
					}
				}
				return true
			})
			return nil
		})
	}
	for _, p := range []string{"../web/static/app.js", "../../deploy/install.sh", "../../deploy/uninstall.sh"} {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range reCall.FindAllStringSubmatch(string(b), -1) {
			s := strings.ReplaceAll(m[1]+m[2], `\'`, "'")
			out[strings.TrimSpace(s)] = p
		}
	}
	return out
}

// Text without a translation is shown in English, so a missing one is only
// listed (make i18n). A broken one is an error.
func TestTranslations(t *testing.T) {
	want := messages(t)
	if len(want) < 400 {
		t.Fatalf("only %d messages found", len(want))
	}
	holes := func(s string) []string {
		h := reHole.FindAllString(s, -1)
		slices.Sort(h)
		return h
	}
	for lang := range Languages {
		if lang == "en" {
			continue
		}
		have := Entries(lang)
		for s, at := range want {
			if have[s] == "" {
				t.Logf("not translated in %s.json: %q (%s)", lang, s, at)
			}
		}
		for en, to := range have {
			if !slices.Equal(holes(en), holes(to)) {
				t.Errorf("%s.json: the placeholders differ in %q and %q", lang, en, to)
			}
		}
	}
}

// The source must stay English so that anyone can work on it.
func TestSourceIsEnglish(t *testing.T) {
	re := regexp.MustCompile(`[\x{C0}-\x{D6}\x{D8}-\x{F6}\x{F8}-\x{24F}\x{1E00}-\x{1EFF}]`)
	for _, root := range []string{"../../internal", "../../cmd", "../../deploy", "../../examples", "../../test", "../../Makefile"} {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || strings.HasSuffix(p, ".vi.md") || strings.HasPrefix(p, "../../internal/i18n/") || filepath.Base(p) == "plugin.json" || filepath.Ext(p) == ".png" {
				return err
			}
			b, _ := os.ReadFile(p)
			for i, l := range strings.Split(string(b), "\n") {
				if re.MatchString(l) {
					t.Errorf("%s:%d is not English: %s", p, i+1, l)
				}
			}
			return nil
		})
	}
}

func TestTranslate(t *testing.T) {
	defer Use("en")
	if err := Use("xx"); err == nil {
		t.Error("unknown language accepted")
	}
	in := "\ninterface wan: PPPoE is missing the password\n"
	if T(in) != in {
		t.Error("English changed")
	}
	Use("vi")
	if s := "PPPoE: a new message nobody translated yet"; T(s) != s {
		t.Error("untranslated text must stay English")
	}
	if got := T(in); got != "\ninterface wan: PPPoE thiếu mật khẩu\n" {
		t.Errorf("got %q", got)
	}
	if got := T("something else entirely 42"); got != "something else entirely 42" {
		t.Errorf("got %q", got)
	}
}
