# Assnetes Handbook

This application serves the documentation of Assnetes in your tenant: the overview, installation, BukhOps, and the design.

With an empty `host` the handbook is reached through the Service `assnetes-handbook-<name>`. Set `host` to publish it through an Ingress; `tls` then asks cert-manager for a certificate. The image also contains the labs, because the two link to each other.
