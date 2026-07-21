# describe_vpc

A command-line tool that prints a detailed, human-readable report of an AWS
VPC and everything attached to it: subnets (grouped into public/private/etc.
layers), route tables, gateways, endpoints, network ACLs, security groups,
network interfaces, instances, flow logs, and cross-VPC connectivity
(peering and Transit Gateway attachments).

## Building

```sh
go build -o describe_vpc ./cmd/describe_vpc
# or: make build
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

## Example

Default-section output (`-no-color`, for a clean copy-paste here) against a small two-AZ VPC — one public and
one private subnet per AZ, an internet gateway, a NAT gateway, an S3 gateway endpoint, one security group, and
one instance. IDs and IPs below are fictional; the shape and formatting are real, produced by the tool's own
report printer against this fixture.

```
  VPC ID:                  vpc-0a1b2c3d4e5f6a7b8
  Name:                    example-prod
  State:                   available
  CIDR:                    10.0.0.0/16
  IPv6 CIDRs:              -
  Tenancy:                 default
  Default VPC:             false
  DHCP options:            dopt-0123456789abcdef0
  dns hostnames:           true
  dns support:             true
  network address usage metrics: false

SUBNET LAYERS
-------------

  public
  /24          Subnet                    Name                    AZ          CIDR         State      Route Table            Default Route
  -----------  ------------------------  ----------------------  ----------  -----------  ---------  ---------------------  ----------------------------------
  10.0.0.0/24  subnet-0aaa111122223333a  example-prod-public-2a  eu-west-2a  10.0.0.0/24  available  rtb-0123456789abcdef4  0.0.0.0/0 -> igw-0123456789abcdef1
  10.0.1.0/24  subnet-0bbb222233334444b  example-prod-public-2b  eu-west-2b  10.0.1.0/24  available  rtb-0123456789abcdef4  0.0.0.0/0 -> igw-0123456789abcdef1

  private
  /24           Subnet                    Name                     AZ          CIDR          State      Route Table            Default Route
  ------------  ------------------------  -----------------------  ----------  ------------  ---------  ---------------------  ----------------------------------
  10.0.20.0/24  subnet-0ccc333344445555c  example-prod-private-2a  eu-west-2a  10.0.20.0/24  available  rtb-0123456789abcdef5  0.0.0.0/0 -> nat-0123456789abcdef2
  10.0.21.0/24  subnet-0ddd444455556666d  example-prod-private-2b  eu-west-2b  10.0.21.0/24  available  rtb-0123456789abcdef5  0.0.0.0/0 -> nat-0123456789abcdef2


ROUTE TABLES (2)
----------------

  rtb-0123456789abcdef4
  ---------------------

  Name: example-prod-public-rt
  Main: false

  Associations

    Scope   Association ID  Subnet                    Subnet Name             State
    ------  --------------  ------------------------  ----------------------  ----------
    subnet  -               subnet-0aaa111122223333a  example-prod-public-2a  associated
    subnet  -               subnet-0bbb222233334444b  example-prod-public-2b  associated

  Routes

    Dest Type  Destination  Target Type       Target                 State   Origin
    ---------  -----------  ----------------  ---------------------  ------  ------
    IPv4 CIDR  10.0.0.0/16  local             local                  active  -
    IPv4 CIDR  0.0.0.0/0    internet gateway  igw-0123456789abcdef1  active  -

  rtb-0123456789abcdef5
  ---------------------

  Name: example-prod-private-rt
  Main: false

  Associations

    Scope   Association ID  Subnet                    Subnet Name              State
    ------  --------------  ------------------------  -----------------------  ----------
    subnet  -               subnet-0ccc333344445555c  example-prod-private-2a  associated
    subnet  -               subnet-0ddd444455556666d  example-prod-private-2b  associated

  Routes

    Dest Type  Destination  Target Type  Target                 State   Origin
    ---------  -----------  -----------  ---------------------  ------  ------
    IPv4 CIDR  10.0.0.0/16  local        local                  active  -
    IPv4 CIDR  0.0.0.0/0    NAT gateway  nat-0123456789abcdef2  active  -


GATEWAYS
--------

  Type      ID                     State      Subnet/Type               Details
  --------  ---------------------  ---------  ------------------------  ----------------------------------
  internet  igw-0123456789abcdef1  -          -                         vpc=vpc-0a1b2c3d4e5f6a7b8 attached
  nat       nat-0123456789abcdef2  available  subnet-0aaa111122223333a  10.0.0.10/203.0.113.10


VPC ENDPOINTS (1)
-----------------

  ID                      Type     State      Service                     Subnets  Route Tables  Security Groups  DNS
  ----------------------  -------  ---------  --------------------------  -------  ------------  ---------------  -----
  vpce-0123456789abcdef3  Gateway  Available  com.amazonaws.eu-west-2.s3  -        -             -                false


NETWORK ACLS (0)
----------------


NETWORK INTERFACES (1)
----------------------

  ID                     Status  Type  Subnet                    Private IP  Public IP     Attachment  Groups                Description
  ---------------------  ------  ----  ------------------------  ----------  ------------  ----------  --------------------  -----------
  eni-0123456789abcdef7  in-use  -     subnet-0aaa111122223333a  10.0.0.42   203.0.113.42  -           sg-0123456789abcdef6  -


INSTANCES (1)
-------------

  ID                   Name                State    Type       Subnet                    Private IP  Public IP
  -------------------  ------------------  -------  ---------  ------------------------  ----------  ------------
  i-0123456789abcdef8  example-prod-web-1  running  t4g.micro  subnet-0aaa111122223333a  10.0.0.42   203.0.113.42


VPC CONNECTIVITY
----------------
```

Real runs also colorize state/status values (green `available`/`running`, etc.) unless `-no-color` is set,
`NO_COLOR` is in the environment, or the terminal reports `TERM=dumb`.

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
go build ./...           # compile
go vet ./...             # static checks
go test ./...            # unit tests
golangci-lint run ./...  # lint (includes gosec)
# or: make check
```

### Layout

```
cmd/describe_vpc/   Flag parsing and process wiring (main.go, cli.go)
internal/vpc/        AWS calls and the VPCReport domain model — no rendering
internal/report/     Everything about turning a VPCReport into terminal output
```

`internal/vpc` has no dependency on `internal/report`; `internal/report`
depends on `internal/vpc` for its data types. This keeps "what a VPC looks
like" separate from "how it's printed" as a real, compiler-enforced
boundary rather than just a file-naming convention.

Resource lookups in `vpc.DescribeVPC` (subnets, route tables, gateways,
security groups, etc.) run concurrently via `golang.org/x/sync/errgroup`, so
the report's latency is roughly that of the single slowest AWS API call
rather than the sum of all of them.

## License

This project is licensed under the GNU General Public License, version 3 or any later version
(`GPL-3.0-or-later`). See [LICENSE](LICENSE).
