// Command nettrap is a THROWAWAY M0-CORE-SPIKE harness binary used inside
// the containers defined in ../../compose.yaml. Not production code.
//
//	nettrap trap  -listen :8080
//	nettrap mock  -listen :8081 -redirect http://10.231.1.10:8080/steal
//	nettrap probe -reach URL... -block URL... -block-follow URL...
//
// probe prints one JSON result per line and exits 0 only if every check
// passed; any unexpected reachability or ambiguous error exits 1.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dipjyotimetia/replow/spikes/core/nettrap"
)

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }

func serve(addr string, h http.Handler) {
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "serve failed")
		os.Exit(3)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: nettrap trap|mock|probe [flags]")
		os.Exit(64)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	listen := fs.String("listen", ":8080", "listen address")
	redirect := fs.String("redirect", "", "redirect target for mock /redirect")
	timeout := fs.Duration("timeout", 3*time.Second, "per-check timeout")
	var reach, block, blockFollow list
	fs.Var(&reach, "reach", "URL that must be reachable (positive control)")
	fs.Var(&block, "block", "URL that must NOT be reachable")
	fs.Var(&blockFollow, "block-follow", "URL whose redirects are followed; final target must NOT be reachable")
	_ = fs.Parse(os.Args[2:])

	switch os.Args[1] {
	case "trap":
		trap := &nettrap.Trap{}
		serve(*listen, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			trap.ServeHTTP(w, r)
			// Hit log for the runner's management path; path only, no headers.
			fmt.Printf("{\"trapHit\":%d,\"path\":%q}\n", trap.Hits(), r.URL.Path)
		}))
	case "mock":
		if *redirect == "" {
			os.Exit(64)
		}
		serve(*listen, nettrap.RedirectMock(*redirect))
	case "probe":
		var checks []nettrap.Check
		for _, u := range reach {
			checks = append(checks, nettrap.Check{Name: "reach", URL: u, WantReach: true})
		}
		for _, u := range block {
			checks = append(checks, nettrap.Check{Name: "block-direct", URL: u})
		}
		for _, u := range blockFollow {
			checks = append(checks, nettrap.Check{Name: "block-redirect", URL: u, Follow: true})
		}
		if len(checks) == 0 {
			os.Exit(64)
		}
		ok := true
		enc := json.NewEncoder(os.Stdout)
		for _, r := range nettrap.Probe(context.Background(), checks, *timeout) {
			_ = enc.Encode(r)
			ok = ok && r.Pass
		}
		if !ok {
			os.Exit(1)
		}
	default:
		os.Exit(64)
	}
}
