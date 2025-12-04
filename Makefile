# Makefile для запуска двух IPFS-узлов на одном localhost одновременно

# Пути к репозиториям
BASE_REPO := ~/.ipfs_node_base
RESOLVER_REPO := ~/.ipfs_node_resolver

# Порты узлов
BASE_SWARM := '["/ip4/0.0.0.0/tcp/4003","/ip4/127.0.0.1/tcp/4005/ws"]'
BASE_API := /ip4/127.0.0.1/tcp/5003
BASE_GATEWAY := /ip4/127.0.0.1/tcp/8082

RESOLVER_SWARM := '["/ip4/0.0.0.0/tcp/4002","/ip4/127.0.0.1/tcp/4004/ws"]'
RESOLVER_API := /ip4/127.0.0.1/tcp/5002
RESOLVER_GATEWAY := /ip4/127.0.0.1/tcp/8081

# Инициализация репозиториев
init:
	ipfs init --repo-dir $(BASE_REPO)
	ipfs init --repo-dir $(RESOLVER_REPO)

# Настройка портов для узла base
config-base:
	ipfs config Addresses.Swarm $(BASE_SWARM) --repo-dir $(BASE_REPO) --json
	ipfs config Addresses.API $(BASE_API) --repo-dir $(BASE_REPO)
	ipfs config Addresses.Gateway $(BASE_GATEWAY) --repo-dir $(BASE_REPO)

# Настройка портов для узла resolver
config-resolver:
	ipfs config Addresses.Swarm $(RESOLVER_SWARM) --repo-dir $(RESOLVER_REPO) --json
	ipfs config Addresses.API $(RESOLVER_API) --repo-dir $(RESOLVER_REPO)
	ipfs config Addresses.Gateway $(RESOLVER_GATEWAY) --repo-dir $(RESOLVER_REPO)

# Полная конфигурация
config: config-base config-resolver

# Запуск демонов одновременно в фоне
daemon:
	@echo "Запуск узла base..."
	ipfs daemon --repo-dir $(BASE_REPO) & \
	BASE_PID=$$!; \
	echo "Запуск узла resolver..." ; \
	ipfs daemon --repo-dir $(RESOLVER_REPO) & \
	RESOLVER_PID=$$!; \
	echo "Оба демона запущены (PID $$BASE_PID и $$RESOLVER_PID). Ждем завершения..."; \
	wait $$BASE_PID $$RESOLVER_PID

.PHONY: init config config-base config-resolver daemon
