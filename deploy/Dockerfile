FROM scratch
COPY runtime/ /
COPY wireguard-node/bin/wireguard-node /usr/local/bin/wireguard-node
COPY deploy/container-entrypoint.sh /usr/local/bin/wireguard-node-entrypoint
ENTRYPOINT ["/usr/local/bin/wireguard-node-entrypoint"]
CMD ["-socket", "/run/wireguard-node/node.sock", "-grpc-socket", "/run/wireguard-node/node-grpc.sock"]
