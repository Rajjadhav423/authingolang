package main

import (
	"authingolang/app"
	"authingolang/config/env"
	"fmt"
)

func main() {
	// cnfg := app.Config{
	// 	Addr: ":8080",
	// }

	// app := app.Application{
	// 	Config: cnfg,
	// }
	// app.Run()

	env.Load()
	port := env.GetString("PORT", ":8001")
	fmt.Println("the port is ", port)
	cnfg := app.NewConfig(port)
	app := app.NewApplication(cnfg)
	app.Run()
}
