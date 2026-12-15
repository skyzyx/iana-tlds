FROM golang:1.26.12-alpine@sha256:d8fb4fff81351d1107e8cf6e1e542e556dcb78bb55e70631c65813e4a4e685dd

RUN apk add --no-cache jq make nodejs wget

WORKDIR /workspace
COPY go.mod go.sum tlds.go tlds-realistic.go Makefile ./

ENTRYPOINT ["make", "build"]
