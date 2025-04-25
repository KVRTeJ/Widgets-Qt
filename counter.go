package main

func init() {
	widgets = append(widgets, `<section><h2>Счётчик</h2><button onclick="let n=Number(this.nextElementSibling.value)+1;this.nextElementSibling.value=n;this.parentNode.lastElementChild.value=Math.floor((n-Number(COUNTER_MODE))/5)">+1</button> <input readonly value=0><p>Каждый пятый щелчок</p><input readonly value=0></section>`)
}
