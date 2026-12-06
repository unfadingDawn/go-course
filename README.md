## Docker Compose

Требуются Docker и Docker Compose. Из корня проекта:

```bash
docker compose up --build
```

HTTP API: `http://localhost:8080`, gRPC: `localhost:9090`.

Порты хоста `8080`, `9090`, `5432` и `6379` должны быть свободны.

Переопределение адреса стенда:

```bash
MOVIE_BASE_URL=http://адрес-доступного-стенда docker compose up --build
```

Остановка:

```bash
docker compose down
```

`down` сохраняет PostgreSQL в именованном volume. Для удаления **всех данных этого
Compose-проекта**:

```bash
docker compose down -v
```

### Переменные окружения приложения

| Переменная | Назначение | Значение в Compose |
| --- | --- | --- |
| `MOVIE_BASE_URL` | URL стенда | `https://homeworksite.site`, переопределяется окружением |
| `HTTP_ADDR` | Адрес HTTP-сервера внутри контейнера | `:8080` |
| `GRPC_ADDR` | Адрес gRPC-сервера внутри контейнера | `:9090` |
| `DATABASE_URL` | DSN PostgreSQL | `postgres://postgres:postgres@postgres:5432/movies?sslmode=disable` |
| `REDIS_ADDR` | Адрес Redis | `redis:6379` |
| `UPSTREAM_TIMEOUT` | Таймаут запроса к стенду | `5s`, переопределяется окружением |
| `OPERATION_TIMEOUT` | Таймаут операции API/подключения при запуске | `30s`, переопределяется окружением |

`.env.example` содержит адреса для запуска Go-приложения на хосте. В Compose
адреса PostgreSQL и Redis заданы отдельно через сетевые имена сервисов.

## Локальный Kubernetes (kind)

Требуются Docker, [kind](https://kind.sigs.k8s.io/) и совместимый с кластером
`kubectl`. Все команды выполняются из корня проекта. Используется отдельный
kubeconfig, чтобы не менять текущий контекст других кластеров.

### 1. Создать кластер и загрузить образ

```bash
mkdir -p "$HOME/.kube"
export KUBECONFIG="$HOME/.kube/go-course.config"
kind create cluster --name go-course --kubeconfig "$KUBECONFIG" --wait 120s
docker build -t catalog-service:hw7 .
kind load docker-image catalog-service:hw7 --name go-course
```

### 2. Применить настройки и запустить зависимости

```bash
kubectl apply -f k8s/configmap.yaml -f k8s/secret.yaml
kubectl apply -f k8s/postgres.yaml -f k8s/redis.yaml
kubectl rollout status deployment/postgres --timeout=300s
kubectl rollout status deployment/redis --timeout=300s
```

### 3. Запустить две реплики приложения

```bash
kubectl apply -f k8s/catalog-deployment.yaml -f k8s/catalog-service.yaml
kubectl rollout status deployment/catalog-service --timeout=3900s
kubectl get deployment catalog-service
kubectl get pods -l app=catalog-service
```

После первого запуска все манифесты можно повторно применить одной командой:

```bash
kubectl apply -f k8s/
```

### 4. Открыть API и проверить запросы

```bash
kubectl port-forward service/catalog-service 8080:8080 9090:9090
```

В другом терминале:

```bash
curl -fsS http://localhost:8080/livez
curl -fsS http://localhost:8080/readyz
curl -fsS 'http://localhost:8080/load-movies?from=1&to=2'
curl -fsS http://localhost:8080/last-movie
curl -fsS 'http://localhost:8080/search?q=Woody'
curl -fsS 'http://localhost:8080/search?q=no-such-movie-xyz'
```

### Результат проверки с двумя готовыми репликами

```text
$ kubectl get deployment catalog-service
NAME              READY   UP-TO-DATE   AVAILABLE   AGE
catalog-service   2/2     2            2           51m

$ kubectl get pods -l app=catalog-service
NAME                               READY   STATUS    RESTARTS   AGE
catalog-service-66dd96bd6c-gnfls   1/1     Running   0          23s
catalog-service-66dd96bd6c-q4skh   1/1     Running   0          40m

$ curl -i 'http://localhost:8080/load-movies?from=1&to=2'
HTTP/1.1 200 OK
Content-Type: application/json

[{"title":"To Rome with Love","director":"Woody Allen","id":1,"year":2012},{"title":"Godzilla","director":"Roland Emmerich","id":2,"year":1998}]
```


### Изменить число реплик

```bash
kubectl scale deployment/catalog-service --replicas=3
kubectl rollout status deployment/catalog-service --timeout=3900s
kubectl get deployment catalog-service
```

Вернуть две реплики:

```bash
kubectl scale deployment/catalog-service --replicas=2
```

### Остановка

Остановить только каталог, сохранив зависимости и данные:

```bash
kubectl scale deployment/catalog-service --replicas=0
```

Остановить port-forward — `Ctrl+C` в его терминале.
Удалить учебный кластер **вместе со всеми его данными**:

```bash
kind delete cluster --name go-course
```
