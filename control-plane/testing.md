# Testing locally
1. Install
   [kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installing-from-release-binaries).
   Do note that it will set your default k8s context to kind.
1. Create a cluster: `kind cluster create`
1. Run `make manifests`
1. Run `make install` This will apply the CRDs
1. Run `make docker-build  IMG=eugeniotampieri/kubedt:dev`
1. Import the image in `kind`: `kind load docker-image eugeniotampieri/kubedt:dev`
1. Run `make deploy IMG=eugeniotampieri/kubedt:dev`
