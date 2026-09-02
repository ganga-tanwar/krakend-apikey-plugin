# KrakenD API Key Validation Plugin

A KrakenD request modifier that rejects requests without a configured API key.
Valid keys are compared in constant time and invalid requests return HTTP `401`.

## Build

Build the plugin with the same Go version and compatible KrakenD/Lura dependency
versions used by the KrakenD image that will load it:

```bash
go test ./...
go build -buildmode=plugin -o apikey-validator.so .
```

Copy `apikey-validator.so` into KrakenD's plugin directory, then start KrakenD
with the plugin directory enabled:

```bash
krakend run -c krakend.json --plugin /etc/krakend/plugins
```

## Configuration

Register the plugin in an endpoint's `extra_config`:

```json
{
	"endpoint": "/private",
	"method": "GET",
	"backend": [
		{
			"url_pattern": "/private"
		}
	],
	"extra_config": {
		"github.com/devopsfaith/krakend/proxy/plugin": {
			"name": ["apikey-validator"],
			"api_keys": ["replace-with-a-secret"],
			"header": "X-API-Key",
			"query_parameter": "api_key"
		}
	}
}
```

`api_key` accepts one key. `api_keys` accepts multiple keys for rotation. The
default header is `X-API-Key`; `query_parameter` is optional and is only used
when the configured header is absent. Configuration without a key fails closed.

Do not commit real keys to the configuration file. Prefer templating, a secrets
manager, or an environment-specific deployment process to provide them.