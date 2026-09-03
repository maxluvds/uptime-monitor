package domain

import (
    "time"
    "github.com/google/uuid"
)

type Target struct {
    ID          uuid.UUID  
    Name        string     
    URL         string     
    Interval    int        
    IsActive    bool       
    LastCheckAt *time.Time 
    CreatedAt   time.Time  
}