IMAGE := rahoff:local

.PHONY: up down test invite

KUBECONFIG_HYDRA ?= $(HOME)/code/infra/pulumi/kubeconfig

test:
	cd server && go vet -tags nodynamic ./... && go test -tags nodynamic ./...

# Build the image and run it detached on http://localhost:8080 (plain http: no IP_HASH_KEY needed).
up:
	docker build -t $(IMAGE) .
	docker volume create rahoff-data
	docker run --rm -d --name rahoff -p 8080:8080 -v rahoff-data:/data:z -e ADDR=:8080 -e ORIGIN=http://localhost:8080 $(IMAGE)
	@echo "http://localhost:8080"

down:
	docker stop rahoff 2>/dev/null || true

# Print a one-time invite link from the cluster: make invite NAME=Rainer
invite:
	@test -n "$$NAME" || { echo 'usage: make invite NAME=<name>'; exit 1; }
	kubectl exec deploy/rahoff -n rahoff --context=admin@hydra --kubeconfig=$(KUBECONFIG_HYDRA) -- /rahoff invite "$$NAME"
