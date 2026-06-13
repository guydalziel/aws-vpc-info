# describe_vpc

A command-line tool that prints a detailed, human-readable report of an AWS
VPC and everything attached to it: subnets (grouped into public/private/etc.
layers), route tables, gateways, endpoints, network ACLs, security groups,
network interfaces, instances, flow logs, and cross-VPC connectivity
(peering and Transit Gateway attachments).

## Building

```sh
go build -o describe_vpc .
```

This produces a `describe_vpc` binary in the current directory (it is
git-ignored, so it won't be committed).

## Credentials

The tool uses the standard AWS SDK credential chain (environment variables,
shared config/credentials files, SSO, EC2/ECS instance roles, etc.) via
`AWS_PROFILE` / `-profile`. It only calls read-only `ec2:Describe*` actions,
so a profile with read-only EC2 access is sufficient.

## Usage

List the VPCs in a region:

```sh
./describe_vpc -region us-east-1 -list-vpcs
```

Describe a VPC by ID or by its `Name` tag:

```sh
./describe_vpc -region us-east-1 -vpc-id vpc-0123456789abcdef0
./describe_vpc -region us-east-1 -name my-prod-vpc
```

### Flags

| Flag         | Description                                                          |
|--------------|-----------------------------------------------------------------------|
| `-region`    | AWS region (defaults to `AWS_REGION`)                                |
| `-profile`   | AWS shared config profile (defaults to `AWS_PROFILE`)                |
| `-vpc-id`    | VPC ID to describe                                                   |
| `-name`      | VPC `Name` tag to describe (alternative to `-vpc-id`)                |
| `-list-vpcs` | List VPCs in the region instead of describing one                   |
| `-sections`  | Comma-separated list of report sections to print (see below)        |
| `-no-color`  | Disable ANSI colors                                                  |
| `-timeout`   | Overall timeout for AWS API calls (default `2m`)                    |

### Sections

By default the report includes: `overview`, `subnet-layers`, `route-tables`,
`gateways`, `endpoints`, `network-acls`, `network-interfaces`, `instances`,
`connectivity`.

Pass `-sections all` for everything, or a custom comma-separated list, e.g.:

```sh
./describe_vpc -region us-east-1 -vpc-id vpc-0123456789abcdef0 \
  -sections overview,subnets,security-groups,flow-logs
```

Available sections: `overview`, `tags`, `dhcp-options`, `subnet-layers`,
`subnets`, `route-tables`, `gateways`, `endpoints`, `network-acls`,
`security-groups`, `network-interfaces`, `instances`, `connectivity`,
`flow-logs`. Several common aliases are also accepted (e.g. `sgs`, `acls`,
`enis`, `routes`, `layers`).

## Development

```sh
go build ./...   # compile
go vet ./...     # static checks
go test ./...    # unit tests
```

Resource lookups in `describeVPC` (subnets, route tables, gateways, security
groups, etc.) run concurrently via `golang.org/x/sync/errgroup`, so the
report's latency is roughly that of the single slowest AWS API call rather
than the sum of all of them.
