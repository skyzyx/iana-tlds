FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa

RUN apk add --no-cache jq make nodejs wget

WORKDIR /workspace
COPY go.mod go.sum tlds.go tlds-realistic.go Makefile ./

ENTRYPOINT ["make", "build"]
