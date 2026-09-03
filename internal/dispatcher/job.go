package dispatcher

import (
	"github.com/google/uuid"
)

type Job struct {
	TargetID uuid.UUID
	URL      string
}
