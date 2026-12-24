package apidocs

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/muhammedeminalan/blocknova-server/internal/protocol"
	"github.com/muhammedeminalan/blocknova-server/internal/rules"
)

// asyncAPI belgenin testte bakılan kısmıdır.
type asyncAPI struct {
	Operations map[string]struct {
		Action   string `json:"action"`
		Messages []ref  `json:"messages"`
	} `json:"operations"`
	Components struct {
		Messages map[string]message `json:"messages"`
		Schemas  map[string]schema  `json:"schemas"`
	} `json:"components"`
}

type ref struct {
	Ref string `json:"$ref"`
}

type message struct {
	Payload  schema `json:"payload"`
	Examples []struct {
		Payload json.RawMessage `json:"payload"`
	} `json:"examples"`
}

type schema struct {
	Const      string            `json:"const"`
	Enum       []string          `json:"enum"`
	Properties map[string]schema `json:"properties"`
	Required   []string          `json:"required"`
}

func load(t *testing.T) asyncAPI {
	t.Helper()
	var doc asyncAPI
	if err := json.Unmarshal(document, &doc); err != nil {
		t.Fatalf("asyncapi.json okunamadı: %v", err)
	}
	return doc
}

// messagesOf bir yönün mesajlarını verir. "receive" sunucunun aldığı, "send" gönderdiğidir.
func (d asyncAPI) messagesOf(t *testing.T, action string) map[string]message {
	t.Helper()
	found := map[string]message{}
	for _, operation := range d.Operations {
		if operation.Action != action {
			continue
		}
		for _, r := range operation.Messages {
			name := r.Ref[strings.LastIndex(r.Ref, "/")+1:]
			m, ok := d.Components.Messages[name]
			if !ok {
				t.Fatalf("%s: components.messages içinde yok", r.Ref)
			}
			found[name] = m
		}
	}
	if len(found) == 0 {
		t.Fatalf("%q yönünde hiç mesaj yok", action)
	}
	return found
}

// fieldsOf bir Go tipinin JSON'daki alan adlarıdır.
func fieldsOf(value any) []string {
	var names []string
	for _, field := range reflect.VisibleFields(reflect.TypeOf(value)) {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// constantsIn bir Go dosyasındaki metin sabitlerinin değerleridir. Sabitler çalışırken
// listelenemez, bu yüzden kaynak dosya okunur. typeName boşsa tipi yazılmamış olanlar gelir.
func constantsIn(t *testing.T, file, typeName string) []string {
	t.Helper()
	source, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var values []string
	for _, decl := range source.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST {
			continue
		}
		for _, spec := range group.Specs {
			constant := spec.(*ast.ValueSpec)
			name := ""
			if ident, ok := constant.Type.(*ast.Ident); ok {
				name = ident.Name
			}
			for _, value := range constant.Values {
				if literal, ok := value.(*ast.BasicLit); ok && literal.Kind == token.STRING && name == typeName {
					text, err := strconv.Unquote(literal.Value)
					if err != nil {
						t.Fatal(err)
					}
					values = append(values, text)
				}
			}
		}
	}
	if len(values) == 0 {
		t.Fatalf("%s içinde %q tipinde sabit bulunamadı", file, typeName)
	}
	return sorted(values)
}

// sorted yinelenenleri atıp sıralar; iki liste böylece sırasına bakılmadan karşılaştırılır.
func sorted(values []string) []string {
	values = slices.Clone(values)
	slices.Sort(values)
	return slices.Compact(values)
}

func same(t *testing.T, what string, documented, inCode []string) {
	t.Helper()
	if !slices.Equal(sorted(documented), sorted(inCode)) {
		t.Errorf("%s farklı:\nbelgede %v\nkodda   %v", what, sorted(documented), sorted(inCode))
	}
}

// Koda eklenen alan belgeye yazılmazsa ya da belgede olmayan bir alan anlatılırsa yakalar.
func TestFieldsMatchTheCode(t *testing.T) {
	doc := load(t)
	for action, value := range map[string]any{"receive": protocol.ClientMessage{}, "send": protocol.ServerMessage{}} {
		var documented []string
		for _, m := range doc.messagesOf(t, action) {
			documented = slices.AppendSeq(documented, maps.Keys(m.Payload.Properties))
		}
		same(t, action+" alanları", documented, fieldsOf(value))
	}
}

// Koda eklenen mesaj türü ya da neden belgede unutulursa yakalar.
func TestTypesAndReasonsMatchTheCode(t *testing.T) {
	doc := load(t)
	documented := slices.Clone(doc.Components.Schemas["errorReason"].Enum)
	for _, m := range doc.Components.Messages {
		documented = append(documented, m.Payload.Properties["type"].Const)
	}
	same(t, "mesaj türleri ve hata nedenleri", documented, constantsIn(t, "../protocol/protocol.go", ""))

	reasons := slices.Concat(doc.Components.Schemas["resultReason"].Enum, doc.Components.Schemas["closedReason"].Enum)
	same(t, "sonuç ve kapanma nedenleri", reasons, constantsIn(t, "../room/event.go", "Reason"))
	same(t, "sonuçlar", doc.Components.Schemas["outcome"].Enum, constantsIn(t, "../room/event.go", "Outcome"))
}

// Okuyan kişi örnekleri kopyalayıp gönderir; örnekler gerçekten geçerli olmalı.
func TestExamplesAreValid(t *testing.T) {
	doc := load(t)
	for action, value := range map[string]any{"receive": protocol.ClientMessage{}, "send": protocol.ServerMessage{}} {
		for name, m := range doc.messagesOf(t, action) {
			if len(m.Examples) == 0 {
				t.Errorf("%s: örnek yok", name)
			}
			for _, example := range m.Examples {
				decoder := json.NewDecoder(bytes.NewReader(example.Payload))
				decoder.DisallowUnknownFields()
				if err := decoder.Decode(reflect.New(reflect.TypeOf(value)).Interface()); err != nil {
					t.Errorf("%s: örnek kodun beklediği biçimde değil: %v", name, err)
				}
				var fields map[string]any
				if err := json.Unmarshal(example.Payload, &fields); err != nil {
					t.Fatal(err)
				}
				if want := m.Payload.Properties["type"].Const; fields["type"] != want {
					t.Errorf("%s: örnekte type %v, olması gereken %s", name, fields["type"], want)
				}
				for _, required := range m.Payload.Required {
					if _, ok := fields[required]; !ok {
						t.Errorf("%s: örnekte zorunlu %q alanı yok", name, required)
					}
				}
				for field := range fields {
					if _, ok := m.Payload.Properties[field]; !ok {
						t.Errorf("%s: örnekteki %q alanı bu mesajda anlatılmamış", name, field)
					}
				}
				if board, ok := fields["board"].(string); ok {
					if _, err := protocol.ParseBoard(board); err != nil {
						t.Errorf("%s: örnekteki tahta bozuk: %v", name, err)
					}
				}
			}
		}
	}
}

// Start örneğindeki parçalar gerçek parça adları olmalı.
func TestStartExampleHasRealPieces(t *testing.T) {
	for _, example := range load(t).Components.Messages["start"].Examples {
		var m protocol.ServerMessage
		if err := json.Unmarshal(example.Payload, &m); err != nil {
			t.Fatal(err)
		}
		if _, err := rules.NewSession(m.Pieces); err != nil || len(m.Pieces) == 0 {
			t.Errorf("parçalar geçersiz: %v, %v", m.Pieces, err)
		}
	}
}

func TestHandlerServesPageAndDocument(t *testing.T) {
	for path, want := range map[string]string{
		"/docs": "text/html; charset=utf-8", "/docs/": "text/html; charset=utf-8", "/docs/asyncapi.json": "application/json",
	} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if got := w.Header().Get("Content-Type"); w.Code != http.StatusOK || got != want || w.Body.Len() == 0 {
			t.Errorf("%s: %d %q, beklenen 200 %q", path, w.Code, got, want)
		}
	}
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/docs/baska", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("olmayan sayfa %d verdi, beklenen 404", w.Code)
	}
}
