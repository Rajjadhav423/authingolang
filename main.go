package main

import (
	"authingolang/app"
)

func main() {
	// cnfg := app.Config{
	// 	Addr: ":8080",
	// }

	// app := app.Application{
	// 	Config: cnfg,
	// }
	// app.Run()

	cnfg := app.NewConfig(":3001")
	app := app.NewApplication(cnfg)
	app.Run()
}
