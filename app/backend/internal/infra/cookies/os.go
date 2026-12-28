package cookies

import "runtime"

// currentOS é o GOOS usado para montar o User-Agent (trocável nos testes).
var currentOS = runtime.GOOS
