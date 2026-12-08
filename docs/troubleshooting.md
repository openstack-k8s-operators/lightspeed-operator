# Troubleshooting

Common issues you might encounter while deploying OpenStack Lightspeed,
plus the known current limitations of the product and their workarounds.

## Known limitations and workarounds

Limitations of OpenStack Lightspeed itself — not issues in your configuration
or deployment.

### Wrong context window size for unrecognized models

Goose, the engine powering the assistant, tries to determine the maximum
context window size (in tokens) of the model it is configured with: by
asking the model listing endpoint of some providers, or by looking the
model up in a built-in catalog of well-known models. For models it cannot
recognize — for example, custom models served behind an OpenAI-compatible
gateway — it silently falls back to a default of 128,000 tokens.

Because that default can differ from the real limit of your model, the
context-usage bar in the Goose TUI shows a wrong limit, and
auto-compaction (Goose summarizing the conversation as it nears the
limit) triggers at the wrong point: too early if your model supports more
context, or too late — failing requests — if it supports less.

To work around this, set the context window size explicitly with the
`GOOSE_CONTEXT_LIMIT` environment variable. `OpenStackAssistant` passes
`spec.env` through to the assistant container, and the variable overrides
all context-window discovery:

```bash
oc edit -n openstack openstackassistant/openstack-assistant
```

Add the variable to `spec.env` (keep any entries that are already there),
with the context window size of your model in tokens as the value:

```yaml
spec:
  env:
    - name: GOOSE_CONTEXT_LIMIT
      value: "131072"
```

Set the value to the maximum context window of your model — check your
provider's documentation for the exact number. A value above the real
limit makes requests fail once the model's actual context is exhausted; a
value below it makes Goose compact the conversation earlier than
necessary.

The OpenStack Operator updates the assistant pod when `spec.env` changes.

## Deployment-specific issues

Issues you may hit while deploying OpenStack Lightspeed. Before diving
into the specific cases below, check what state the `OpenStackLightspeed`
custom resource is in:

```bash
oc describe -n <namespace> openstacklightspeed
```

Look at the `OpenStackLightspeedReady` condition — it indicates overall
readiness. `False`/`Unknown` means the engine, database, or OKP hasn't
converged yet.

### lightspeed-stack (engine) pod not becoming healthy

```bash
oc logs -n <namespace> deploy/lightspeed-stack-deployment -c lightspeed-service-api
oc logs -n <namespace> deploy/lightspeed-stack-deployment -c ogx
```

Usual causes: bad/unreachable `models[].llmEndpoint`, invalid `apitoken`,
or a missing `tlsCACertBundle` for a self-signed endpoint. ogx logs
the actual auth/TLS error from the provider.

### PostgreSQL pod not starting

```bash
oc logs -n <namespace> deploy/lightspeed-postgres-server
```

Shrinking `spec.database.size` below the existing PVC is rejected (not
supported in place). Revert the size, or delete/recreate the PVC to
actually shrink it (loses data).

### ImagePullBackOff on any operator-managed pod

The OKP pod comes from `registry.redhat.io`, not
`quay.io`:

```console
Failed to pull image "registry.redhat.io/...": unauthorized: Please login to the Red Hat Registry using your Customer Portal credentials.
```

Means the pull secret is missing `registry.redhat.io` credentials — see the
[registry-access steps](install_guide.md#access-to-registry-images) to fix and verify with the documented `oc run`
test.

### CA bundle errors

If `tlsCACertBundle` causes a CA parsing error, check every key in the
ConfigMap's `data` for valid PEM data and no stray whitespace (all keys
are parsed, not just one named `cert`).

---

**Still stuck?** See the [documentation home](index.md) for the repos to file an issue against.
When filing one, include `oc describe -n openstack-lightspeed
openstacklightspeed` output, pod logs, and your CR spec — **redact API
tokens, endpoint URLs/hostnames, and any retrieved context from all
three** before posting, since these are public issue trackers.
