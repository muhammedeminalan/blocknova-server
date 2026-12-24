package internal

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Bu test mimariyi korur: hangi paket hangisini kullanabilir?
//
// Mimari yalnızca belgede yazsaydı, aceleyle eklenen tek bir import onu sessizce bozardı.
// Burada yazdığı için bozulduğu anda test kırmızı olur.

const module = "github.com/muhammedeminalan/blocknova-server/internal/"

// allowed her paketin kullanabileceği proje içi paketlerdir.
//
// Yön hep içe doğrudur: ws → lobby → room → rules. En içteki rules kimseyi tanımaz.
// Yeni paket açınca buraya da eklenir; eklenmezse test kalır. Böylece her yeni paketin
// yeri bilinçli olarak seçilir.
var allowed = map[string][]string{
	"rules":    {},
	"room":     {"rules"},
	"lobby":    {"room"},
	"protocol": {"rules"},
	"ws":       {"lobby", "room", "protocol", "rules"},
	"apidocs":  {},                    // iki sabit dosya verir; koda yalnızca testi bakar
	"bot":      {"protocol", "rules"}, // sahte oyuncu: sunucunun içini değil, yalnızca mesajları bilir
}

// pureForbidden rules paketinde yasak olan standart paketlerdir. Kurallar aynı girdiye her zaman
// aynı sonucu vermeli; saat, rastgelelik ve ağ bunu bozar.
var pureForbidden = []string{"net", "net/http", "os", "time", "math/rand", "math/rand/v2", "context", "log/slog"}

func TestPackagesOnlyDependInwards(t *testing.T) {
	err := filepath.WalkDir(".", func(file string, entry fs.DirEntry, err error) error {
		// Test dosyaları serbesttir: örnekleri okumak için os paketine ihtiyaçları var.
		if err != nil || entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return err
		}
		// "ws/conn.go" → "ws"
		pkg, _, _ := strings.Cut(filepath.ToSlash(file), "/")
		rules, known := allowed[pkg]
		if !known {
			t.Errorf("%s: %q paketi allowed listesinde yok", file, pkg)
			return nil
		}
		// ImportsOnly: dosyanın yalnızca import kısmı okunur, gerisine gerek yok.
		source, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range source.Imports {
			name, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if inner, ok := strings.CutPrefix(name, module); ok && !slices.Contains(rules, path.Clean(inner)) {
				t.Errorf("%s: %s paketi %s paketini kullanamaz", file, pkg, inner)
			}
			if pkg == "rules" && slices.Contains(pureForbidden, name) {
				t.Errorf("%s: kurallar %q paketini kullanamaz", file, name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
