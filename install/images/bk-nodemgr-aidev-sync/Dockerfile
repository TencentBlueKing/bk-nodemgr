ARG BKAI_INIT_IMAGE=mirrors.tencent.com/build/blueking/bk-aidev-init:0.1.7
FROM ${BKAI_INIT_IMAGE}

WORKDIR /app
COPY support-files /app/
COPY bk-nodemgr-adminclient /usr/local/bin/bk-nodemgr-adminclient
COPY --chown=10001:10001 package /app/package
