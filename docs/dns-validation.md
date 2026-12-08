# RND-07.8 — DNS validation
The synthetic lifecycle test composes router authorization, resolver policy,
SOCKS guard, actual framed TCP DNS exchange against a local fixture, response
validation and cache. It exercises failure debounce, alternate resolver
selection, explicit transition blocking and generation isolation. The test
manually drives the coordinator sequence; no production orchestration is
claimed. Fixture evidence is synthetic.
CI adds repeated integration runs and time-bounded mutation fuzzing.
Acceptance for production remains gated on actual DoH/DoT and UDP tests,
trusted bootstrap, authenticated IPC and persisted generation, actual
RouterOS firewall/routing and packet capture under failover, DNSSEC or
appropriate independent integrity probes, real core integration and measured
RB4011 resources. No provider traffic or live router changes.
