#syntax=docker/dockerfile:1

FROM ghcr.io/uniget-org/tools/uniget:0.30.7@sha256:066680a7a7e0a6d9a7d63a7bc66f8a7c2ac02f1a50ba77dedf8f40d2c38de4ad AS uniget
FROM ghcr.io/uniget-org/tools/git:2.56.1@sha256:4a5226e4e943068d18b27061fe949db9269bb45c821054e1dc21a24a91a962c0 AS git
FROM ghcr.io/uniget-org/tools/go:1.27.4@sha256:38c424595e6f15df4850f5ed5a5eeba85dd6c0c103bdb248964338dde4c8ad99 AS go
FROM ghcr.io/uniget-org/tools/make:4.4.1 AS make

FROM ubuntu:26.04@sha256:2431ef40ba297198424288808116592542a461063c4abe97e2bbe048582b8d49
COPY --link --from=uniget / /usr/local
COPY --link --from=git / /usr/local
COPY --link --from=go / /usr/local
COPY --link --from=make / /usr/local