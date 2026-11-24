package main

import "fmt"

type Employee struct {
	ID int
	Name string
	Type string 
	SalaryOfMonth int
}

func (employee *Employee) calcYearSalary() int {
	return employee.SalaryOfMonth * 12
}
 
func main() {
	var employee Employee = Employee{
		ID: 1,
		Name: "jeck",
		Type: "dev",
		SalaryOfMonth: 2000,
	}

	fmt.Println(employee.calcYearSalary())
}