package sqlite2mysql

import "strings"

func PlanReport() string {
	var builder strings.Builder

	for _, plan := range DefaultPlans() {
		builder.WriteString(plan.Name)
		if len(plan.DependsOn) > 0 {
			builder.WriteString(" | depends_on=")
			builder.WriteString(strings.Join(plan.DependsOn, ","))
		}
		if len(plan.JSONColumns) > 0 {
			builder.WriteString(" | json=")
			builder.WriteString(strings.Join(plan.JSONColumns, ","))
		}
		if len(plan.TimeColumns) > 0 {
			builder.WriteString(" | time=")
			builder.WriteString(strings.Join(plan.TimeColumns, ","))
		}
		builder.WriteString("\n")
	}

	return builder.String()
}
