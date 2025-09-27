package main

import "github.com/deenikarim/sauri"

type Application struct {
	App *sauri.Sauri
}

func main() {
	s := InitApp()
	s.AppSauri.ListenAndServe()

}
