package mypackage2

import (
	"fmt"
	"github.com/google/uuid"
)

func myFunc() {
	s := "gopher"
	fmt.Printf("Hello and welcome, %s!\n", s)
	uuid := uuid.New()
	fmt.Printf("Hello and welcome, %s!\n", uuid)
	for i := 1; i <= 5; i++ {
		//TIP <p>To start your debugging session, right-click your code in the editor and select the Debug option.</p> <p>We have set one <icon src="AllIcons.Debugger.Db_set_breakpoint"/> breakpoint
		// for you, but you can always add more by pressing <shortcut actionId="ToggleLineBreakpoint"/>.</p>
		fmt.Println("i =", 100/i)
	}
}

func MyFunc() {
	uuid := uuid.New()
	fmt.Printf("MyFunc  Hello and welcome, %s!\n", uuid)
}
