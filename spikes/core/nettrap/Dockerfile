# THROWAWAY M0-CORE-SPIKE harness image. NOT BUILT by the implementing agent.
# TODO(before any run): replace the tag with an immutable digest
#   golang:1.27.4@sha256:<digest>
# verified by a human; the tag alone is not a pinned dependency.
FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod ./
COPY spikes/core/nettrap ./spikes/core/nettrap
ENV CGO_ENABLED=0 GOFLAGS=-trimpath GOTOOLCHAIN=local
RUN go build -o /out/nettrap ./spikes/core/nettrap/cmd/nettrap

FROM scratch
COPY --from=build /out/nettrap /nettrap
USER 65532:65532
ENTRYPOINT ["/nettrap"]
