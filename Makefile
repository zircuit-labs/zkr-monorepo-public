default: build

build:
	docker buildx bake -f build/docker-bake.hcl image-op-node

.PHONY: default build
