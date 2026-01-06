# Relationships
Iridium support relationships in its form and table components based off your underlying model and the name associated with your components.

## Relationships
* One-to-one
* One-to-Many
* Many-to-Many

## Accessing data through a relationship
To access data through a relationship, you can use `dot` notiation

```go
import (
    "time"
    "gorm.io/gorm"
)

type User struct {
    ID           uint          `gorm:"primaryKey"`
    Name         string
    Appointments []Appointment `gorm:"foreignKey:UserID"`
}

type Appointment struct {
    ID       uint      `gorm:"primaryKey"`
    UserID   uint      // foreign key
    Name     string
    Date     time.Time
    Location string
}
```

Accessing in a form component for the user model

```go
FormInput("Appointments[0].Name") // Will render the fist appointment's name
```