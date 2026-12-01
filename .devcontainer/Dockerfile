#syntax=docker/dockerfile:1

FROM ghcr.io/uniget-org/tools/uniget:0.30.5@sha256:7d7ea091f841efb67b0813cfc1ced7fc8a5b090310ca5fe285ca06313fe2c3f4 AS uniget
FROM ghcr.io/uniget-org/tools/git:2.56.0@sha256:8aefdab2251e4b126db5a4e8733c7420ec75194cfda002f3571e8dab29353893 AS git
FROM ghcr.io/uniget-org/tools/go:1.27.4@sha256:38c424595e6f15df4850f5ed5a5eeba85dd6c0c103bdb248964338dde4c8ad99 AS go
FROM ghcr.io/uniget-org/tools/make:4.4.1 AS make

FROM ubuntu:26.04@sha256:d66b366dac61b575bee2aef07e9c26e8070096fbe84a3d4d3eb0da069b5d76db
COPY --link --from=uniget / /usr/local
COPY --link --from=git / /usr/local
COPY --link --from=go / /usr/local
COPY --link --from=make / /usr/local