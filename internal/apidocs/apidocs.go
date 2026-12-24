package apidocs

import (
	_ "embed" // aşağıdaki go:embed satırları için gerekir
	"net/http"
)

// go:embed dosyayı derleme sırasında programın içine koyar. Böylece sunucu tek dosya olarak
// taşınır; yanında belge klasörü götürmek gerekmez.

//go:embed asyncapi.json
var document []byte

//go:embed page.html
var page []byte

// Handler belge sayfasını ve belgenin kendisini verir.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /docs", serve("text/html; charset=utf-8", page))
	mux.HandleFunc("GET /docs/{$}", serve("text/html; charset=utf-8", page)) // sonda / ile de açılsın
	mux.HandleFunc("GET /docs/asyncapi.json", serve("application/json", document))
	return mux
}

// serve hep aynı içeriği veren bir cevaplayıcı üretir.
func serve(contentType string, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		// Tarayıcı içeriğe bakıp başka bir tür olduğuna kendisi karar vermesin.
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(body) // hata yalnızca okuyan taraf gidince olur; yapılacak bir şey yoktur
	}
}
