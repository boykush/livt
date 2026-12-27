# check=skip=InvalidDefaultArgInFrom

# livt's own glossary and domain rules, with the livt that serves them over MCP,
# for people who use livt. Built and pushed by .github/workflows/mcp-image.yml.
#
# The workflow reads the Go version from .mise.toml and passes it in. No default
# here, so that file stays the one place it is set.
ARG GO_VERSION
FROM golang:${GO_VERSION} AS build
WORKDIR /src
# With .git, so the binary is stamped with the tag it was built from, which is
# the version the server names in its handshake.
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/livt .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/livt /usr/local/bin/livt
# Only what people who use livt are meant to look up. The rest of this livt
# repository stays out, so no tool can return it however the server is exposed.
COPY ubiquitous/ /livt/ubiquitous/
COPY automations/ /livt/automations/
WORKDIR /livt
EXPOSE 8080
# The listen address is the only thing a caller changes, so it is the argument.
ENTRYPOINT ["/usr/local/bin/livt", "mcp", "--http"]
CMD ["0.0.0.0:8080"]
