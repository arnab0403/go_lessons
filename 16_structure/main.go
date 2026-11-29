package main

import (
	"fmt"
	"time"
)

// order struct
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time
}


/* Creating a constructor of order struct */
func newOrder(id string, amount float32, status string) *order {
	order := order{
		id:     id,
		amount: amount,
		status: status,
	}

	return &order
}

/* 	reciver type  - passing the copy of the object 
	if we don't pass the pointer of the object then the value of the original
	object will not change beacuse we are just chaing the value of the copy of the object  
*/
// func (o order) changeStatus(status string) {
// 	o.status = status
// }

/* 	 reciver type  - passing the object pointer */
func (o *order) changeStatusWithPointer(status string) {
	o.status = status
}

/* creating a function for get a variable */
func (o order) getAmount() float32 {
	return o.amount
}

func main() {

	/*
		if we don't set anything here
		then that value will be zero value

		int => 0, float => 0, string => "", bool => false
	*/
	// order := order{
	// 	id:     "1",
	// 	amount: 50.00,
	// 	status: "pending",
	// }

	// assign a value after creation of the object
	// order.createdAt = time.Now()

	// fmt.Println("Order details", order)

	// access a single variable from the structure
	// fmt.Println("Your order status is", order.status)

	/**
		IMP -- this will not gonna chnage the value because,
		we are just senidng the copy of the object
	**/
	// order.changeStatus("confirmed")
	// fmt.Println(order)

	// order.changeStatusWithPointer("Delivered")
	// fmt.Println(order)

	// fmt.Println("Price of the order", order.getAmount())

	// newOrder := newOrder("1", 50.25, "packed")

	// newOrder.changeStatusWithPointer("devlivery")
	// fmt.Println(newOrder)

	// creating a struct with out declraing the name 
	order := struct{
		id string 
		amount float32
		status string 
	}{"1", 50.55, "cancelled"}

	fmt.Println(order)
}
