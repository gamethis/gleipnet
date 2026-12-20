# Validator image for the container acceptance level (ADR-0055).
# The gleip binary is static (CGO_ENABLED=0), so the image needs no base:
# scratch is built into Docker and is never pulled. Certificates are
# mounted read-only at run time from the run's temporary folder.
FROM scratch
COPY gleip /gleip
EXPOSE 8443
ENTRYPOINT ["/gleip"]
