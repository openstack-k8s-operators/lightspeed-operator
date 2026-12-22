ARG GOLANG_BUILDER=registry.access.redhat.com/ubi10/go-toolset:1.26
ARG OPERATOR_BASE_IMAGE=registry.access.redhat.com/ubi10/ubi-minimal:latest
# Build the manager binary
FROM ${GOLANG_BUILDER} AS builder
ARG TARGETOS
ARG TARGETARCH
ARG GOMAXPROCS

ARG GO_BUILD_EXTRA_ARGS="-tags strictfipsruntime"
ARG GO_BUILD_EXTRA_ENV_ARGS="CGO_ENABLED=1 GO111MODULE=on"

WORKDIR /workspace
# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum
# cache deps before building and copying source so that we don't need to re-download as much
# and so that source changes don't invalidate our downloaded layer
RUN go mod download

# Copy the go source
COPY cmd/main.go cmd/main.go
COPY api/ api/
COPY internal/ internal/

USER root

# Build
# the GOARCH has not a default value to allow the binary be built according to the host where the command
# was called. For example, if we call make docker-build in a local env which has the Apple Silicon M1 SO
# the docker BUILDPLATFORM arg will be linux/arm64 when for Apple x86 it will be linux/amd64. Therefore,
# by leaving it empty we can ensure that the container and binary shipped on it will have the same platform.
RUN env ${GO_BUILD_EXTRA_ENV_ARGS} GOMAXPROCS=${GOMAXPROCS} GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build ${GO_BUILD_EXTRA_ARGS} -a -o manager cmd/main.go

# Use distroless as minimal base image to package the manager binary
# Refer to https://github.com/GoogleContainerTools/distroless for more details
FROM ${OPERATOR_BASE_IMAGE}
WORKDIR /
COPY --from=builder /workspace/manager .
USER 65532:65532
# fips140=auto (FIPS on when the node is in FIPS mode) is a Red Hat go-toolset-only
# value; upstream Go would panic on it, so set it on the image, not in cmd/main.go
ENV GODEBUG=fips140=auto

ARG IMAGE_COMPONENT="openstack-lightspeed"
ARG IMAGE_NAME="lightspeed-operator"
ARG IMAGE_VERSION="0.1.0"
ARG IMAGE_SUMMARY="Openstack Lightspeed Operator"
ARG IMAGE_DESC="This image includes the openstack-k8s-operators/lightspeed-operator"
ARG IMAGE_TAGS="cn-openstack openstack lightspeed"
ARG STREAM
ARG GIT_REVISION

LABEL com.redhat.component="${IMAGE_COMPONENT}" \
      name="${IMAGE_NAME}" \
      version="${IMAGE_VERSION}" \
      summary="${IMAGE_SUMMARY}" \
      io.k8s.name="${IMAGE_NAME}" \
      io.k8s.description="${IMAGE_DESC}" \
      io.openshift.tags="${IMAGE_TAGS}" \
      org.label-schema.vcs-url="https://github.com/openstack-k8s-operators/lightspeed-operator" \
      s2i.openstack.org/stream=${STREAM} \
      org.opencontainers.image.revision=${GIT_REVISION} \
      org.opencontainers.image.title="OpenStack Lightspeed Operator" \
      org.opencontainers.image.description="${IMAGE_DESC}" \
      org.opencontainers.image.source="https://github.com/openstack-k8s-operators/lightspeed-operator"

ENTRYPOINT ["/manager"]
