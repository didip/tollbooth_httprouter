## tollbooth_httprouter

[httprouter](https://github.com/julienschmidt/httprouter) middleware for rate limiting HTTP requests.

Requires [tollbooth](https://github.com/didip/tollbooth) v9 and Go 1.25 or newer.

## Five Minutes Tutorial

```go
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/didip/tollbooth_httprouter"
	"github.com/julienschmidt/httprouter"
)

func Index(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	fmt.Fprint(w, "Welcome!\n")
}

func Hello(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	fmt.Fprintf(w, "hello, %s!\n", ps.ByName("name"))
}

func main() {
	router := httprouter.New()

	// Create a limiter that allows 1 request per second.
	lmt := tollbooth.NewLimiter(1, nil)

	// Pick how to find the client IP address. Defaults to RemoteAddr.
	lmt.SetIPLookup(limiter.IPLookup{
		Name:           "X-Real-IP",
		IndexFromRight: 0,
	})

	// Index route without limiting.
	router.GET("/", Index)

	// Hello route with limiting.
	router.GET("/hello/:name", tollbooth_httprouter.LimitHandler(Hello, lmt))

	log.Fatal(http.ListenAndServe(":8080", router))
}
```
