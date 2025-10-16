package main

import (
	"fmt"
	"os"

	"github.com/samber/do/v2"
	"github.com/willie68/dodemo/service"
)

var inj = do.New()

type dofservice interface {
	FDoIt() string
}

type doservice interface {
	DoIt() string
}

func main() {
	name := os.Args[1]
	service.Init(inj)
	fmt.Printf("Using factory: %s\n", do.MustInvokeAs[dofservice](inj).FDoIt())
	fmt.Printf("Hello %s: answer %s\n", name, do.MustInvokeNamed[doservice](inj, name).DoIt())
}
