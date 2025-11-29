package main

import "strconv"

func gatherFilters(values map[string][]string) (map[string]string, error) {
	filters := make(map[string]string)
	for k, vs := range values {
		if len(vs) == 0 {
			continue
		}
		v := vs[0]
		// Validate numeric-like fields to ensure clients don't pass invalid numbers
		switch k {
		case "id", "questionsCount", "age", "assignedByDoctorId", "assignedToPatientId", "testId":
			if _, err := strconv.Atoi(v); err != nil {
				return nil, err
			}
		}
		filters[k] = v
	}
	return filters, nil
}
