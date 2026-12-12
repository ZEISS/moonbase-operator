# Kubernetes 🌑 Moonbase Operator

[![Release](https://github.com/zeiss/moonbase-operator/actions/workflows/release.yml/badge.svg)](https://github.com/zeiss/moonbase-operator/actions/workflows/release.yml)
[![Taylor Swift](https://img.shields.io/badge/secured%20by-taylor%20swift-brightgreen.svg)](https://twitter.com/SwiftOnSecurity)
[![Volkswagen](https://auchenberg.github.io/volkswagen/volkswargen_ci.svg?v=1)](https://github.com/auchenberg/volkswagen)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

A Kubernetes operator for creating [🌑 Moonbase](https://github.com/zeiss/moonbase) installations.

## Installation

[Helm](https://helm.sh/) can be used to install the `moonbase-operator` to your Kubernetes cluster.

```shell
helm repo add moonbase-operator https://zeiss.github.io/moonbase-operator
helm repo update
helm search repo moonbase-operator
```

## Usage

The `moonbase-operator` uses a `Moonbase` custom resource to define the desired state of a Moonbase zone.

```yaml
apiVersion: moonbase.zeiss.com/v1alpha1
kind: Moonbase
metadata:
  name: team-delta
spec:
  name: team-delta
  namespace: team-delta
  config:
    version: 1.0.0
```

> `config` is used to override the default values of the Moonbase release.

## License

[Apache 2.0](/LICENSE)