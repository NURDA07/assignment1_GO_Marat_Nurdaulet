package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | %s | Monthly salary: %.2f",
		e.ID,
		e.Name,
		e.MonthlySalary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | %s | Rate: %.2f | Hours: %.2f | Pay: %.2f",
		e.ID,
		e.Name,
		e.HourlyRate,
		e.HoursWorked,
		e.HourlyRate*e.HoursWorked,
	)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.employees[id] = e

	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}

func Run() {
	c := NewCompany()

	full := FullTimeEmployee{
		ID:            1,
		Name:          "Nurdaulet",
		MonthlySalary: 500000,
	}

	part := PartTimeEmployee{
		ID:          2,
		Name:        "Dias",
		HourlyRate:  3000,
		HoursWorked: 80,
	}

	if err := c.AddEmployee(full.ID, full); err != nil {
		fmt.Println("Error:", err)
	}

	if err := c.AddEmployee(part.ID, part); err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
