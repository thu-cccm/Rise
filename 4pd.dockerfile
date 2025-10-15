ARG ARCH=amd64

FROM harbor.4pd.io/rise-io/camp/golang:1.23.rc3-${ARCH} AS build

WORKDIR /go/src/app

COPY go.mod go.sum .
RUN go mod tidy 
COPY . .
RUN make generate && make linux

FROM harbor.4pd.io/rise-io/core/alpine:3.18.6.rc1-${ARCH}
RUN mkdir -p /apps/logs
COPY --from=build /go/src/app/build/ /apps/
COPY --from=build /go/src/app/config/ /apps/config/