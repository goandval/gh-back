.PHONY: compose-up compose-down

compose-up:
	docker compose --file docker/docker-compose.yaml --project-name taxi up --build --detach --no-color

compose-down:
	docker compose --file docker/docker-compose.yaml --project-name taxi down
