#!/bin/sh
kubectl config use-context kind-kind
make manifests
make install
make docker-build  IMG=docker.io/eugeniotampieri/kubedt:dev
kind load docker-image docker.io/eugeniotampieri/kubedt:dev
make deploy IMG=docker.io/eugeniotampieri/kubedt:dev

