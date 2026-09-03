package domain

import (
    "time"
    "github.com/google/uuid"
)

type Check struct {
    ID           uuid.UUID 
    TargetID     uuid.UUID 
    Status       string    
    StatusCode   int       
    ResponseTime int64     
    ErrorMsg     *string   
    CheckedAt    time.Time
}