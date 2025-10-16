package service

import (
	"fmt"

	"github.com/samber/do/v2"
)

type serviceFactory struct {
}

type service struct {
	Name string
}

func (s *serviceFactory) FDoIt() string {
	return "ServiceFactory"
}

func (s *service) DoIt() string {
	return fmt.Sprintf("My name is %s", s.Name)
}

func Init(inj do.Injector) {
	do.ProvideValue(inj, &serviceFactory{})
	for _, name := range []string{"MyService", "YourService", "OurService"} {
		do.ProvideNamedValue(inj, name, &service{Name: name})
	}
}
