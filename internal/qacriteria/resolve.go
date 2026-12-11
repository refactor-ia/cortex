// Package qacriteria resolves the evaluation criteria of one QA task type,
// caller-first.
package qacriteria

import "github.com/refactor-ia/cortex/internal/qarole"

// Status is the explicit outcome of criteria resolution.
type Status string

const (
	// StatusResolved reports criteria combined from the caller and the task type.
	StatusResolved Status = "resolved"
	// StatusUnknown reports a task type outside the six QA roles.
	StatusUnknown Status = "unknown"
	// StatusAmbiguous reports a caller request whose criteria cannot be trusted.
	StatusAmbiguous Status = "ambiguous"
)

// CallerCriterion is one criterion the caller supplies.
type CallerCriterion struct {
	Criterion qarole.Criterion
	Content   string
}

// Source is one caller-supplied criteria set.
type Source struct {
	Criteria []CallerCriterion
}

// Resolution is the explicit outcome of resolving criteria for one task type.
type Resolution struct {
	TaskType qarole.RoleID
	Status   Status
	Criteria []qarole.Criterion
}

// Resolve resolves criteria for one task type, caller-first.
//
// Caller criteria are authoritative: they keep their supplied order and the role
// criteria of the task type are appended in catalog order without repeating a
// criterion the caller already named. Matching is exact.
//
// The task type is checked first, so an unsupported one stays unknown whatever
// the caller supplies. Otherwise more than one caller source, or one criterion
// supplied twice with different content, is ambiguous. Both outcomes carry no
// criteria.
func Resolve(taskType qarole.RoleID, sources ...Source) Resolution {
	contracts, err := qarole.ValidateSquad([]qarole.RoleID{taskType})
	if err != nil {
		return Resolution{TaskType: taskType, Status: StatusUnknown}
	}
	if len(sources) > 1 {
		return Resolution{TaskType: taskType, Status: StatusAmbiguous}
	}

	contract := contracts[0]
	content := make(map[qarole.Criterion]string, len(contract.Criteria))
	criteria := make([]qarole.Criterion, 0, len(contract.Criteria))
	if len(sources) == 1 {
		for _, caller := range sources[0].Criteria {
			supplied, exists := content[caller.Criterion]
			if !exists {
				content[caller.Criterion] = caller.Content
				criteria = append(criteria, caller.Criterion)
				continue
			}
			if supplied != caller.Content {
				return Resolution{TaskType: taskType, Status: StatusAmbiguous}
			}
		}
	}
	for _, criterion := range contract.Criteria {
		if _, exists := content[criterion]; exists {
			continue
		}
		content[criterion] = ""
		criteria = append(criteria, criterion)
	}
	return Resolution{TaskType: taskType, Status: StatusResolved, Criteria: criteria}
}
