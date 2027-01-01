# homeplane-runtime

The shared Go library behind every [homeplane](https://homeplane.io)
provider: the device contract, the generic DRA driver side, and the
provider scaffolding. A provider implements its vendor protocol and device
payloads; everything else — ResourceSlice publishing, the claim-status
reconciler, the ProviderConfig controllers, `main()` — comes from here.

```
go get github.com/homeplaneio/homeplane-runtime
```

## Packages

### `contract`

The single source of truth for the homeplane device contract
(see [design/device-contract.md](design/device-contract.md)):

- the shared DRA slice attribute names (`homeplane.io/kind`, `id`,
  `address`, `model`, …),
- the device kinds (`light`, `switch`, `thermostat`, `battery`, …),
- one typed payload struct per kind and side (`LightStatus`,
  `ThermostatSpec`, …) — the flat claim-data / XR-status / MR field names
  are derived from these structs by reflection, so code and contract
  cannot drift,
- `Data` helpers for building payloads (`Carry`, `SetStatus`,
  `AdvanceMotion`, `AdvanceEvent`).

`go run ./contract/gen > kinds.json` emits the language-neutral artifact
the non-Go consumers vendor: function-home-compose and
function-home-install (field mapping, metric monitors) and
homeplane-matter (codec drift test). CI fails when `kinds.json` is stale.
Depends on the standard library only.

### `dra`

The generic DRA driver side every provider shares:

- `Driver{Vendor: "shelly"}` derives the driver name, pool label, and
  slice/device naming.
- `Inventory` is how a provider hands over discovered devices
  (`SinglePool` for the common one-pool case; multi-pool for gateways
  with sessions). The `Publisher` owns slice chunking, pool generation
  bookkeeping, the never-wipe rule for empty snapshots, and an optional
  restart `RetainWindow` for lossy discovery.
- `SetupClaimStatus` runs the claim-status controller around a single
  provider callback, the `StatusReader`: resolve the allocated device
  from its slice attributes, read live state, return the flat contract
  payload plus `Health`. It returns a `Nudger` (`All()` / `Devices(…)`)
  so vendor events re-enqueue claims at event latency;
  `WatchAddressedObject` re-polls claims when a managed resource's
  observed state changes.

RBAC: `rbac/provider-rbac.yaml.tmpl` is the canonical ClusterRole
(resourceslices CRUD, resourceclaims read, resourceclaims/status write);
provider CI checks each repo's copy against it.

### `providerconfig`

`Setup(mgr, o, Kinds{…})` runs the namespaced + cluster-scoped
ProviderConfig controllers from the provider's `v1alpha1` types.

### `bootstrap`

`bootstrap.Run(Options{…})` is the provider `main()`: flags, logger,
scheme, manager, metrics, feature flags, change logs, and the CRD gate.
The provider supplies its vendor flags and a `Setup` hook that wires the
vendor client, discoverer, DRA publisher, and controllers.

## Minimal provider

```go
func main() {
	bootstrap.Run(bootstrap.Options{
		Name:    "provider-example",
		Version: version.Version,
		Schemes: []func(*runtime.Scheme) error{apis.AddToScheme},
		Setup: func(a bootstrap.SetupArgs) error {
			driver := dra.Driver{Vendor: "example"}
			inv := dra.SinglePool("lan", discoverDevices)
			pub := dra.NewPublisher(a.Manager.GetClient(), driver, inv, a.Logger, dra.PublisherOptions{})
			if err := a.Manager.Add(pub); err != nil {
				return err
			}
			_, err := dra.SetupClaimStatus(a.Manager, a.Options, driver, reader, dra.ClaimStatusOptions{})
			return err
		},
	})
}
```

## Versioning

Semver, `v0.x` while the provider fleet migrates. This module is the one
place that pins the crossplane-runtime / controller-runtime / k8s.io
versions; providers inherit them. Contract changes are additive-only:
new kinds and new optional fields — renaming or removing a field is a
breaking change for every provider and for function-home-compose.

## License

[Apache 2.0](LICENSE)
