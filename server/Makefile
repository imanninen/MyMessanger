PROTO_ROOT := ../proto

.PHONY: proto
proto:
	protoc --proto_path=$(PROTO_ROOT) --go_out=. --go_opt=module=server $(PROTO_ROOT)/messenger/v1/*.proto
