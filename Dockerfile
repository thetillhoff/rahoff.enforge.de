# build
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY server ./server
RUN CGO_ENABLED=0 go build -tags nodynamic -o /out/rahoff ./server
RUN mkdir -p /data

# run
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/rahoff /rahoff
COPY --from=build --chown=nonroot:nonroot /data /data
ENV DATA_DIR=/data ADDR=:80
EXPOSE 80
VOLUME ["/data"]
USER nonroot:nonroot
ENTRYPOINT ["/rahoff"]
