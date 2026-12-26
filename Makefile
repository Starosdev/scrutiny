.ONESHELL: # Applies to every targets in the file! .ONESHELL instructs make to invoke a single instance of the shell and provide it with the entire recipe, regardless of how many lines it contains.
.SHELLFLAGS = -ec

########################################################################################################################
# Global Env Settings
########################################################################################################################

GO_WORKSPACE ?= /go/src/github.com/analogj/scrutiny

COLLECTOR_BINARY_NAME = scrutiny-collector-metrics
COLLECTOR_ZFS_BINARY_NAME = scrutiny-collector-zfs
COLLECTOR_PERF_BINARY_NAME = scrutiny-collector-performance
COLLECTOR_MDADM_BINARY_NAME = scrutiny-collector-mdadm
COLLECTOR_FILESYSTEM_BINARY_NAME = scrutiny-collector-filesystem
COLLECTOR_BTRFS_BINARY_NAME = scrutiny-collector-btrfs
COLLECTOR_OMNIBUS_BINARY_NAME = scrutiny-collector-omnibus
WEB_BINARY_NAME = scrutiny-web
LD_FLAGS =
# Leave out commit state and local paths, so the same source and Go version give the same binary.
GO_BUILD_FLAGS = -buildvcs=false -trimpath

STATIC_TAGS =
# enable multiarch docker image builds
DOCKER_TARGETARCH_BUILD_ARG =
ifdef TARGETARCH
DOCKER_TARGETARCH_BUILD_ARG := $(DOCKER_TARGETARCH_BUILD_ARG) --build-arg TARGETARCH=$(TARGETARCH)
endif

# enable to build static binaries.
ifdef STATIC
export CGO_ENABLED = 0
LD_FLAGS := $(LD_FLAGS) -extldflags=-static
STATIC_TAGS := $(STATIC_TAGS) -tags "static netgo"
endif
ifdef GOOS
COLLECTOR_BINARY_NAME := $(COLLECTOR_BINARY_NAME)-$(GOOS)
COLLECTOR_ZFS_BINARY_NAME := $(COLLECTOR_ZFS_BINARY_NAME)-$(GOOS)
COLLECTOR_PERF_BINARY_NAME := $(COLLECTOR_PERF_BINARY_NAME)-$(GOOS)
COLLECTOR_MDADM_BINARY_NAME := $(COLLECTOR_MDADM_BINARY_NAME)-$(GOOS)
COLLECTOR_FILESYSTEM_BINARY_NAME := $(COLLECTOR_FILESYSTEM_BINARY_NAME)-$(GOOS)
COLLECTOR_BTRFS_BINARY_NAME := $(COLLECTOR_BTRFS_BINARY_NAME)-$(GOOS)
COLLECTOR_OMNIBUS_BINARY_NAME := $(COLLECTOR_OMNIBUS_BINARY_NAME)-$(GOOS)
WEB_BINARY_NAME := $(WEB_BINARY_NAME)-$(GOOS)
LD_FLAGS := $(LD_FLAGS) -X main.goos=$(GOOS)
endif
ifdef GOARCH
COLLECTOR_BINARY_NAME := $(COLLECTOR_BINARY_NAME)-$(GOARCH)
COLLECTOR_ZFS_BINARY_NAME := $(COLLECTOR_ZFS_BINARY_NAME)-$(GOARCH)
COLLECTOR_PERF_BINARY_NAME := $(COLLECTOR_PERF_BINARY_NAME)-$(GOARCH)
COLLECTOR_MDADM_BINARY_NAME := $(COLLECTOR_MDADM_BINARY_NAME)-$(GOARCH)
COLLECTOR_FILESYSTEM_BINARY_NAME := $(COLLECTOR_FILESYSTEM_BINARY_NAME)-$(GOARCH)
COLLECTOR_BTRFS_BINARY_NAME := $(COLLECTOR_BTRFS_BINARY_NAME)-$(GOARCH)
COLLECTOR_OMNIBUS_BINARY_NAME := $(COLLECTOR_OMNIBUS_BINARY_NAME)-$(GOARCH)
WEB_BINARY_NAME := $(WEB_BINARY_NAME)-$(GOARCH)
LD_FLAGS := $(LD_FLAGS) -X main.goarch=$(GOARCH)
endif
ifdef GOARM
COLLECTOR_BINARY_NAME := $(COLLECTOR_BINARY_NAME)-$(GOARM)
COLLECTOR_ZFS_BINARY_NAME := $(COLLECTOR_ZFS_BINARY_NAME)-$(GOARM)
COLLECTOR_PERF_BINARY_NAME := $(COLLECTOR_PERF_BINARY_NAME)-$(GOARM)
COLLECTOR_MDADM_BINARY_NAME := $(COLLECTOR_MDADM_BINARY_NAME)-$(GOARM)
COLLECTOR_FILESYSTEM_BINARY_NAME := $(COLLECTOR_FILESYSTEM_BINARY_NAME)-$(GOARM)
COLLECTOR_BTRFS_BINARY_NAME := $(COLLECTOR_BTRFS_BINARY_NAME)-$(GOARM)
COLLECTOR_OMNIBUS_BINARY_NAME := $(COLLECTOR_OMNIBUS_BINARY_NAME)-$(GOARM)
WEB_BINARY_NAME := $(WEB_BINARY_NAME)-$(GOARM)
endif
# Add .exe extension when building for Windows (native or cross-compile)
ifeq ($(OS),Windows_NT)
COLLECTOR_BINARY_NAME := $(COLLECTOR_BINARY_NAME).exe
COLLECTOR_ZFS_BINARY_NAME := $(COLLECTOR_ZFS_BINARY_NAME).exe
COLLECTOR_PERF_BINARY_NAME := $(COLLECTOR_PERF_BINARY_NAME).exe
COLLECTOR_MDADM_BINARY_NAME := $(COLLECTOR_MDADM_BINARY_NAME).exe
COLLECTOR_FILESYSTEM_BINARY_NAME := $(COLLECTOR_FILESYSTEM_BINARY_NAME).exe
COLLECTOR_BTRFS_BINARY_NAME := $(COLLECTOR_BTRFS_BINARY_NAME).exe
COLLECTOR_OMNIBUS_BINARY_NAME := $(COLLECTOR_OMNIBUS_BINARY_NAME).exe
WEB_BINARY_NAME := $(WEB_BINARY_NAME).exe
else ifeq ($(GOOS),windows)
COLLECTOR_BINARY_NAME := $(COLLECTOR_BINARY_NAME).exe
COLLECTOR_ZFS_BINARY_NAME := $(COLLECTOR_ZFS_BINARY_NAME).exe
COLLECTOR_PERF_BINARY_NAME := $(COLLECTOR_PERF_BINARY_NAME).exe
COLLECTOR_MDADM_BINARY_NAME := $(COLLECTOR_MDADM_BINARY_NAME).exe
COLLECTOR_FILESYSTEM_BINARY_NAME := $(COLLECTOR_FILESYSTEM_BINARY_NAME).exe
COLLECTOR_BTRFS_BINARY_NAME := $(COLLECTOR_BTRFS_BINARY_NAME).exe
COLLECTOR_OMNIBUS_BINARY_NAME := $(COLLECTOR_OMNIBUS_BINARY_NAME).exe
WEB_BINARY_NAME := $(WEB_BINARY_NAME).exe
endif

########################################################################################################################
# Binary
########################################################################################################################
.PHONY: all
all: binary-all

.PHONY: binary-all
binary-all: binary-collector binary-collector-zfs binary-collector-performance binary-collector-mdadm binary-web binary-collector-filesystem binary-collector-btrfs binary-collector-omnibus
	@echo "built all web and collector binary targets"


.PHONY: binary-clean
binary-clean:
	go clean

.PHONY: binary-dep
binary-dep:
	go mod vendor

.PHONY: binary-test
binary-test: binary-dep
	go test -v $(STATIC_TAGS) ./...

.PHONY: binary-test-coverage
binary-test-coverage: binary-dep
	go test -coverprofile=coverage.txt -covermode=atomic -v $(STATIC_TAGS) ./...

.PHONY: catalog-lint
catalog-lint:
	go run ./webapp/backend/cmd/catalog-lint -strict

.PHONY: catalog-fix
catalog-fix:
	go run ./webapp/backend/cmd/catalog-lint -write

.PHONY: binary-collector
binary-collector: binary-dep
	go build $(GO_BUILD_FLAGS) -ldflags "$(LD_FLAGS)" -o $(COLLECTOR_BINARY_NAME) $(STATIC_TAGS) ./collector/cmd/collector-metrics/
ifneq ($(OS),Windows_NT)
	chmod +x $(COLLECTOR_BINARY_NAME)
	file $(COLLECTOR_BINARY_NAME) || true
	ldd $(COLLECTOR_BINARY_NAME) || true
	./$(COLLECTOR_BINARY_NAME) || true
endif

.PHONY: binary-collector-zfs
binary-collector-zfs: binary-dep
	go build $(GO_BUILD_FLAGS) -ldflags "$(LD_FLAGS)" -o $(COLLECTOR_ZFS_BINARY_NAME) $(STATIC_TAGS) ./collector/cmd/collector-zfs/
ifneq ($(OS),Windows_NT)
	chmod +x $(COLLECTOR_ZFS_BINARY_NAME)
	file $(COLLECTOR_ZFS_BINARY_NAME) || true
	ldd $(COLLECTOR_ZFS_BINARY_NAME) || true
	./$(COLLECTOR_ZFS_BINARY_NAME) || true
endif

.PHONY: binary-collector-performance
binary-collector-performance: binary-dep
	go build $(GO_BUILD_FLAGS) -ldflags "$(LD_FLAGS)" -o $(COLLECTOR_PERF_BINARY_NAME) $(STATIC_TAGS) ./collector/cmd/collector-performance/
ifneq ($(OS),Windows_NT)
	chmod +x $(COLLECTOR_PERF_BINARY_NAME)
	file $(COLLECTOR_PERF_BINARY_NAME) || true
	ldd $(COLLECTOR_PERF_BINARY_NAME) || true
	./$(COLLECTOR_PERF_BINARY_NAME) || true
endif

.PHONY: binary-collector-mdadm
binary-collector-mdadm: binary-dep
	go build $(GO_BUILD_FLAGS) -ldflags "$(LD_FLAGS)" -o $(COLLECTOR_MDADM_BINARY_NAME) $(STATIC_TAGS) ./collector/cmd/collector-mdadm/
ifneq ($(OS),Windows_NT)
	chmod +x $(COLLECTOR_MDADM_BINARY_NAME)
	file $(COLLECTOR_MDADM_BINARY_NAME) || true
	ldd $(COLLECTOR_MDADM_BINARY_NAME) || true
	./$(COLLECTOR_MDADM_BINARY_NAME) || true
endif

.PHONY: binary-collector-filesystem
binary-collector-filesystem: binary-dep
	go build $(GO_BUILD_FLAGS) -ldflags "$(LD_FLAGS)" -o $(COLLECTOR_FILESYSTEM_BINARY_NAME) $(STATIC_TAGS) ./collector/cmd/collector-filesystem/
ifneq ($(OS),Windows_NT)
	chmod +x $(COLLECTOR_FILESYSTEM_BINARY_NAME)
	file $(COLLECTOR_FILESYSTEM_BINARY_NAME) || true
	ldd $(COLLECTOR_FILESYSTEM_BINARY_NAME) || true
	./$(COLLECTOR_FILESYSTEM_BINARY_NAME) || true
endif

.PHONY: binary-collector-btrfs
binary-collector-btrfs: binary-dep
	go build $(GO_BUILD_FLAGS) -ldflags "$(LD_FLAGS)" -o $(COLLECTOR_BTRFS_BINARY_NAME) $(STATIC_TAGS) ./collector/cmd/collector-btrfs/
ifneq ($(OS),Windows_NT)
	chmod +x $(COLLECTOR_BTRFS_BINARY_NAME)
	file $(COLLECTOR_BTRFS_BINARY_NAME) || true
	ldd $(COLLECTOR_BTRFS_BINARY_NAME) || true
	./$(COLLECTOR_BTRFS_BINARY_NAME) || true
endif

.PHONY: binary-collector-omnibus
binary-collector-omnibus: binary-dep
	go build $(GO_BUILD_FLAGS) -ldflags "$(LD_FLAGS)" -o $(COLLECTOR_OMNIBUS_BINARY_NAME) $(STATIC_TAGS) ./collector/cmd/collector-omnibus/
ifneq ($(OS),Windows_NT)
	chmod +x $(COLLECTOR_OMNIBUS_BINARY_NAME)
	file $(COLLECTOR_OMNIBUS_BINARY_NAME) || true
	./$(COLLECTOR_OMNIBUS_BINARY_NAME) || true
endif

.PHONY: package-collector-omnibus
package-collector-omnibus:
	GOOS= GOARCH= GOARM= go run ./build/package-collector-omnibus \
		--target-os "$(GOOS)" \
		--target-arch "$(GOARCH)" \
		--target-arm "$(GOARM)"

.PHONY: binary-web
binary-web: binary-dep
	go build $(GO_BUILD_FLAGS) -ldflags "$(LD_FLAGS)" -o $(WEB_BINARY_NAME) $(STATIC_TAGS) ./webapp/backend/cmd/scrutiny/
ifneq ($(OS),Windows_NT)
	chmod +x $(WEB_BINARY_NAME)
	file $(WEB_BINARY_NAME) || true
	ldd $(WEB_BINARY_NAME) || true
	./$(WEB_BINARY_NAME) || true
endif

########################################################################################################################
# Binary
########################################################################################################################

.PHONY: binary-frontend
# reduce logging, disable angular-cli analytics for ci environment
binary-frontend: export NPM_CONFIG_LOGLEVEL = warn
binary-frontend: export NG_CLI_ANALYTICS = false
binary-frontend:
	cd webapp/frontend
	npm ci
	npm run build:prod

.PHONY: binary-frontend-test-coverage
# reduce logging, disable angular-cli analytics for ci environment
binary-frontend-test-coverage:
	cd webapp/frontend
	npm ci
	npx ng test --watch=false --browsers=ChromeHeadless --code-coverage

########################################################################################################################
# Docker
# NOTE: these docker make targets are only used for local development (not used by Github Actions/CI)
# NOTE: docker-web and docker-omnibus build the frontend internally via multi-stage Docker builds.
########################################################################################################################
.PHONY: docker-collector
docker-collector:
	@echo "building collector docker image"
	docker build $(DOCKER_TARGETARCH_BUILD_ARG) -f docker/Dockerfile.collector -t ghcr.io/starosdev/scrutiny-dev:collector .

.PHONY: docker-collector-omnibus
docker-collector-omnibus:
	@echo "building collector omnibus docker image"
	docker build $(DOCKER_TARGETARCH_BUILD_ARG) -f docker/Dockerfile.collector-omnibus -t ghcr.io/starosdev/scrutiny-dev:collector-omnibus .

.PHONY: docker-collector-zfs
docker-collector-zfs:
	@echo "building ZFS collector docker image"
	docker build $(DOCKER_TARGETARCH_BUILD_ARG) -f docker/Dockerfile.collector-zfs -t ghcr.io/starosdev/scrutiny-dev:collector-zfs .

.PHONY: docker-collector-performance
docker-collector-performance:
	@echo "building performance collector docker image"
	docker build $(DOCKER_TARGETARCH_BUILD_ARG) -f docker/Dockerfile.collector-performance -t ghcr.io/starosdev/scrutiny-dev:collector-performance .

.PHONY: docker-collector-mdadm
docker-collector-mdadm:
	@echo "building MDADM collector docker image"
	docker build $(DOCKER_TARGETARCH_BUILD_ARG) -f docker/Dockerfile.collector-mdadm -t ghcr.io/starosdev/scrutiny-dev:collector-mdadm .
.PHONY: docker-collector-btrfs
docker-collector-btrfs:
	@echo "building Btrfs collector docker image"
	docker build $(DOCKER_TARGETARCH_BUILD_ARG) -f docker/Dockerfile.collector-btrfs -t ghcr.io/starosdev/scrutiny-dev:collector-btrfs .

.PHONY: docker-web
docker-web:
	@echo "building web docker image"
	docker build $(DOCKER_TARGETARCH_BUILD_ARG) -f docker/Dockerfile.web -t ghcr.io/starosdev/scrutiny-dev:web .

.PHONY: docker-omnibus
docker-omnibus:
	@echo "building omnibus docker image"
	docker build $(DOCKER_TARGETARCH_BUILD_ARG) -f docker/Dockerfile -t ghcr.io/starosdev/scrutiny-dev:omnibus .
