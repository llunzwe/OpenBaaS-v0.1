package main

// Role definitions for healthcare patient records
type Role string

const (
	RoleHealthcareProvider Role = "healthcare_provider"
	RolePatient            Role = "patient"
	RoleRegulator          Role = "regulator"
)
