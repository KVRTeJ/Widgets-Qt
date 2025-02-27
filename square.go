package main

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
)

func init() {
	widgets = append(widgets, `<section><h2>Квадрат числа</h2><form onsubmit="event.preventDefault();fetch('/square?n='+encodeURIComponent(this.n.value)).then(r=>r.text()).then(x=>document.querySelector('output').value=x)"><input name=n required><button>Вычислить</button><output></output></form></section>`)
	http.HandleFunc("/square", func(w http.ResponseWriter, r *http.Request) {
		n, e := strconv.ParseFloat(r.URL.Query().Get("n"), 64)
		if e != nil || math.IsNaN(n) || math.Abs(n) > math.Sqrt(limit) {
			http.Error(w, "Некорректное число", 400)
			return
		}
		fmt.Fprint(w, n*n)
	})
}
