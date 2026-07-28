package controller

import dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"

const (
	// typeAvailable represents the status of the reconciliation
	typeAvailable = "Available"
	// typeProgressing represents the status used when the CRD is being reconciled
	typeProgressing = "Progressing"
	// typeDegraded represents the status used when the CRD has encountered an error
	typeDegraded = "Degraded"
)

var (
	jobOwnerKey = ".metadata.controller"
	apiGVStr    = dsddtv1.GroupVersion.String()
)
