package company

import "fmt"

// Employee is implemented by every kind of employee in the company.
type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time employee #%d: %s, salary %.2f per month", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time employee #%d: %s, rate %.2f per hour, %.2f hours worked", e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

// Company stores different employee types behind the Employee interface.
type Company struct {
	Employees map[uint64]Employee
}

// NewCompany creates an empty company.
func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

// AddEmployee adds an employee unless the ID is already in use.
func (c *Company) AddEmployee(id uint64, employee Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.Employees[id] = employee
	return nil
}

// ListEmployees prints the details of every employee.
func (c *Company) ListEmployees() {
	if len(c.Employees) == 0 {
		fmt.Println("No employees.")
		return
	}

	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}

// RunDemo demonstrates storing different employee types in one map.
func RunDemo() {
	company := NewCompany()

	if err := company.AddEmployee(1, FullTimeEmployee{
		ID:            1,
		Name:          "Aigerim",
		MonthlySalary: 450000,
	}); err != nil {
		fmt.Println("Error:", err)
	}

	if err := company.AddEmployee(2, PartTimeEmployee{
		ID:          2,
		Name:        "Dias",
		HourlyRate:  2500,
		HoursWorked: 80,
	}); err != nil {
		fmt.Println("Error:", err)
	}

	company.ListEmployees()
}
