package main

import (
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
)

var widgets = []string{}
var before = true
var limit = 1.7976931348623157e308

func page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<!doctype html><meta name="viewport" content="width=device-width"><style>body{font:18px system-ui;max-width:520px;margin:6vh auto;background:#eef2f6;color:#173142}section{padding:24px;background:white;border-radius:18px;margin:20px}input,button{font:inherit;padding:10px;border:1px solid #ccd;border-radius:8px;max-width:50%}button{background:#155d54;color:white}output{display:block;margin-top:16px}</style>`)
	for _, s := range widgets {
		fmt.Fprint(w, strings.ReplaceAll(s, "COUNTER_MODE", fmt.Sprint(before)))
	}
}
func main() {
	sort.Strings(widgets)
	http.HandleFunc("/", page)
	log.Println("http://127.0.0.1:8091")
	log.Fatal(http.ListenAndServe("127.0.0.1:8091", nil))
}
