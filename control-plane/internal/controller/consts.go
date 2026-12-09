package controller

import kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"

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
	apiGVStr    = kubedtv1.GroupVersion.String()
)
