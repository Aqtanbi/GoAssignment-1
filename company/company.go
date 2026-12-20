package company

import "fmt"

type Employee interface {
	GetDetails() string
}
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary int
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  int
	HoursWorked int
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-Time] ID: %d | Name %s | Monthly Salary: %d", e.ID, e.Name, e.MonthlySalary)
}
func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Part-Time] ID: %d | Name %s | Hourly rate: %d | Hours worked: %d", e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}
func (c Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID: %d already exists", id)
	}
	c.employees[id] = e
	return nil
}
func (c *Company) ListEmployees() {
	for _, emp := range c.employees {
		fmt.Println(emp.GetDetails())
	}
}
