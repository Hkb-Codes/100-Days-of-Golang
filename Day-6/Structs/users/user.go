package users

import (
	"errors"
	"fmt"
	"time"
)

type User struct {
	firstName string
	lastName  string
	birthDate string
	// age       int
	CreatedAt time.Time
}

type Admin struct{
	Email string
	Password string
	// compostion 
	User User
}

func NewAdmin(email,password string)Admin{
	return Admin{
		Email: email,
		Password: password,
		User: User{
			firstName: "Admin",
			lastName: "Admin",
			birthDate: "-----",
		},
	}
}


func NewUser(firstName,lastName,birthDate string)(*User,error){
if firstName==""||lastName==""||birthDate==""{
	return nil, errors.New("")
}
return &User{
	firstName: firstName,
	lastName: lastName,
	birthDate: birthDate,
	CreatedAt:time.Now(),
},nil
/*
There are 2 more important, practical things behind this pattern:

It is easy to return nil on an error: The biggest advantage of returning a pointer (*User) is that if validation fails, you can simply write return nil, errors.New(...). If the return type were a standard User, you would also have to return an empty User{} struct along with the error.

It is 100% memory-safe in Go: In languages like C or C++, returning the address (&) of a variable created inside a function destroys the memory (creating a dangling pointer). However, the Go compiler automatically understands (through escape analysis) that this pointer will be used outside the function. Therefore, Go automatically allocates this User struct on the heap memory so that the data remains safe even after the function finishes executing.
*/
	// return  nil,nil
}


func (u *User)ClearUserName(){
	u.firstName=""
	u.lastName=""
	u.birthDate=""
}

func (u *User)OutputString(){
	fmt.Println(u.firstName,u.lastName,u.birthDate)
}

/*
Go Struct: Composition vs Embedding – Key Notes

User User   // named field

→ This is Composition (Admin has-a User).
Composition (named field):Access: admin.User.firName, admin.User.OutputString()
Methods NOT promoted → must use .User.Method()

Embedding (for promotion):go

User        // no field name → anonymous field

→ This is Embedding.
Embedding benefits:Fields promoted → admin.firName (direct access)
Methods promoted → admin.OutputString(), admin.ClearUserName() (direct call)

Method receiver rules (works in both cases):Method defined on *User (pointer receiver)
Can call on pointer: appUser.OutputString() ✓
Can call on value: admin.User.OutputString() ✓ → Go auto takes address (&admin.User)

Best choice:Want clear separation → use Composition (User User)
Want inheritance-like behavior → use Embedding (User)


*/