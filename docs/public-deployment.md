# Local deployment configuration

This public snapshot excludes deployment keys, service binaries, and the local GeoIP database. Build service binaries from source and supply a separately licensed GeoIP database if you enable that feature.

Copy `docker/.env.example` to `docker/.env` for a local Compose deployment. Replace all `REPLACE_ME` values and configure local service credentials. Keep the database and object storage credentials in agreement across the services that use them. Use fresh secrets and configure matching signing and verification keys for JWT/OIDC according to your deployment. Do not commit generated keys or populated environment files.
