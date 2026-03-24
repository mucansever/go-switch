# go-switch

A bare-bones Layer 2 network switch in Go using Linux TAP interfaces.

Each TAP interface is a port on the switch. The switch learns MAC addresses and forwards Ethernet frames between ports (unicast to known destinations, flood to all ports for unknown ones).

## Requirements

- Linux (I use Lima on macOS for my setup)
- Go 1.21+

## Build

```bash
GOOS=linux go build -o go-switch .
```

## Run

```bash
sudo ./go-switch -ports tap0,tap1
```

This creates TAP interfaces `tap0` and `tap1` if they don't exist, then starts forwarding frames between them.

## Testing with network namespaces

```bash
# Create two isolated network stacks
sudo ip netns add ns1
sudo ip netns add ns2

# Move TAP interfaces into them
sudo ip link set tap0 netns ns1
sudo ip link set tap1 netns ns2

# Assign IPs and bring them up
sudo ip netns exec ns1 ip addr add 10.0.0.1/24 dev tap0
sudo ip netns exec ns1 ip link set tap0 up
sudo ip netns exec ns2 ip addr add 10.0.0.2/24 dev tap1
sudo ip netns exec ns2 ip link set tap1 up

# Ping across the switch
sudo ip netns exec ns1 ping 10.0.0.2
```

## Cleanup

```bash
sudo ip netns del ns1
sudo ip netns del ns2
```
