# Assnetes Lab

This application serves five exercises that run the code of Assnetes in the browser. Each one has a goal and a button that checks what you have done. The pages are in English, the code you write is in Russian, and each lab explains the words it needs.

| Exercise | What you do | Whose code it runs |
|---|---|---|
| The first document | Write a manifest in the 1C language | `pkg/manifest` and `pkg/perevod`, which `1сctl` uses |
| The report | Ask in the query language of 1C which namespace restarts the most | `pkg/zapros` |
| The check | Write an operator that refuses deployments nobody answers for | `pkg/obrabotka`, the runtime of the operators |
| The second signature | Scale a deployment by an entry in a ledger | the operator `glavnaya-kniga` |
| The reversal | Undo a bad update without changing the journal, and close the month | the operator `glavnaya-kniga` |

The code is compiled to WebAssembly. The API server is kept in memory, and Flux is simulated. The pages load nothing from other hosts, and your progress stays in your browser.

With an empty `host` the labs are reached through the Service `assnetes-lab-<name>`. Set `host` to publish them through an Ingress; `tls` then asks cert-manager for a certificate.
