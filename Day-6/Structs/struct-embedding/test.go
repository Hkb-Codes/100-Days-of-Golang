package main

import "fmt"

type animal struct {
	name string
}

func (a *animal) Speak() {
	fmt.Println("My name is: ", a.name)
}

type dog struct{
	animal 
	breed string

}


func main() {
	d:= dog{
		animal: animal{name:"Buddy"},
		breed: "Labrador",
	}
	d.Speak()
	c:= &d
	c.Speak()
}

/*
# Value vs. Pointer Receivers & Embedding
1.Struct Embedding: Embedding animal inside dog promotes animal's methods to dog, allowing direct calls like d.Speak().

2.Automatic Referencing & Dereferencing: When calling methods on addressable variables (d or c := &d), Go automatically translates calls:
->Value variable on pointer receiver: d.Speak() becomes (&d.animal).Speak().

->Pointer variable on value receiver: c.Speak() becomes (*c).animal.Speak().

=> 3 Core Differences Between Receivers:

1.Mutation: A pointer receiver (func (a *animal)) modifies the original struct; a value receiver (func (a animal)) modifies only a copy.

2.Interface Satisfaction (Method Sets): If a method has a pointer receiver (*T), only *T implements the interface (passing T causes a compile error). If it has a value receiver (T), both T and *T implement the interface.

3.Non-Addressable Values: Calling a pointer-receiver method directly on a temporary literal (dog{...}.Speak()) fails because literals have no memory address to take with &.
*/