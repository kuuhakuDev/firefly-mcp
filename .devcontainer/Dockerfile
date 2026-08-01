FROM golang:1.26.5-bookworm

# Runs the devcontainer as the same uid (1000) as the host user, so files and
# git repos created in the workspace keep consistent ownership and git does not
# trigger the "dubious ownership" protection.
ARG USERNAME=dev
ARG USER_UID=1000
ARG USER_GID=1000

RUN groupadd --gid ${USER_GID} ${USERNAME} \
    && useradd --uid ${USER_UID} --gid ${USER_GID} -m ${USERNAME} \
    && mkdir -p /go \
    && chown -R ${USERNAME}:${USERNAME} /go

ENV GOPATH=/go \
    PATH=$PATH:/go/bin
