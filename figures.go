package main

func init() {
	widgets = append(widgets, `<section><h2>Вращение фигур</h2><svg viewBox="0 0 300 200" stroke="red" fill="none"><path d="M30 100H130"><animateTransform attributeName="transform" type="rotate" from="0 80 100" to="360 80 100" dur="1.570796s" repeatCount="indefinite"/></path><path d="M270 100L220 50 170 100 220 150Z"><animateTransform attributeName="transform" type="rotate" from="0 220 100" to="-360 220 100" dur="3.141593s" repeatCount="indefinite"/></path></svg></section>`)
}
