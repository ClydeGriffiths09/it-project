.DEFAULT_GOAL := help

COMPOSE := docker compose
.PHONY: help up down restart logs ps migrate create-admin

help:
	@printf '%s\n' \
		'make up            — собрать и запустить проект' \
		'make down          — остановить проект' \
		'make restart       — перезапустить проект' \
		'make logs          — показать логи' \
		'make ps            — показать состояние контейнеров' \
		'make migrate       — применить миграции' \
		'make create-admin  — создать первого администратора'

up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

restart:
	$(COMPOSE) restart

logs:
	$(COMPOSE) logs -f

ps:
	$(COMPOSE) ps

migrate:
	$(COMPOSE) run --rm migrate

create-admin:
	@if [ ! -t 0 ]; then echo 'Для ввода пароля нужен терминал' >&2; exit 1; fi
	$(COMPOSE) run --rm migrate
	$(COMPOSE) build app
	@set -e; \
		printf 'Логин администратора: ' >&2; \
		IFS= read -r admin_login; \
		terminal_state=$$(stty -g); \
		trap 'stty "$$terminal_state"' EXIT HUP INT TERM; \
		printf 'Пароль администратора: ' >&2; \
		stty -echo; \
		IFS= read -r admin_password; \
		stty "$$terminal_state"; \
		trap - EXIT HUP INT TERM; \
		printf '\n' >&2; \
		printf '%s\n' "$$admin_password" | $(COMPOSE) run --rm -T --no-deps --entrypoint ./create-admin app "$$admin_login"; \
		unset admin_password

