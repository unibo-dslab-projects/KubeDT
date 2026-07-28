#!/bin/sh
kubectl config use-context kind-kind
make manifests
make install
make docker-build  IMG=docker.io/eugeniotampieri/dsddt:dev
kind load docker-image docker.io/eugeniotampieri/dsddt:dev
make deploy IMG=docker.io/eugeniotampieri/dsddt:dev

