# Build definitions for Zircuit's op-node service

target "image-op-node" {
    context = "."
    dockerfile = "./build/op-node.Dockerfile"
    tags = ["op-node-public:latest"]
}
