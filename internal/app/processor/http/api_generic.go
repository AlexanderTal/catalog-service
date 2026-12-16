package rprocessor

import (
	"net/http"
	"net/http/pprof"

	"github.com/gorilla/mux"
)

func vGenericRegPprof(r *mux.Router) {
	r.HandleFunc("/debug/pprof", pprofIndex).Methods(http.MethodGet)
	r.HandleFunc("/debug/pprof/", pprof.Index).Methods(http.MethodGet)
	r.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline).Methods(http.MethodGet)
	r.HandleFunc("/debug/pprof/profile", pprof.Profile).Methods(http.MethodGet)
	r.HandleFunc("/debug/pprof/symbol", pprof.Symbol).Methods(http.MethodGet, http.MethodPost)
	r.HandleFunc("/debug/pprof/trace", pprof.Trace).Methods(http.MethodGet)

	r.Handle("/debug/pprof/allocs", pprof.Handler("allocs")).Methods(http.MethodGet)
	r.Handle("/debug/pprof/block", pprof.Handler("block")).Methods(http.MethodGet)
	r.Handle("/debug/pprof/goroutine", pprof.Handler("goroutine")).Methods(http.MethodGet)
	r.Handle("/debug/pprof/heap", pprof.Handler("heap")).Methods(http.MethodGet)
	r.Handle("/debug/pprof/mutex", pprof.Handler("mutex")).Methods(http.MethodGet)
	r.Handle("/debug/pprof/threadcreate", pprof.Handler("threadcreate")).Methods(http.MethodGet)
}

func pprofIndex(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/debug/pprof/", http.StatusMovedPermanently)
}
