# Relationships
:::info
Relationships are only supported when a form uses the `GORM` driver.
:::
Iridium support basic relationships between GORM models as part of your form.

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