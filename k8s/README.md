# Kubernetes Manifests

Эта директория содержит все необходимые Kubernetes манифесты для деплоя MyMessenger.

## Структура

- `namespace.yaml` - Namespace для приложения
- `postgres-*.yaml` - Конфигурация PostgreSQL (Secret, ConfigMap, PVC, Deployment, Service)
- `app-*.yaml` - Конфигурация приложения (Secret, ConfigMap, Deployment, Service)
- `serial-com-*.yaml` - Конфигурация сервиса для работы с COM портами
- `ingress.yaml` - Ingress для доступа к приложению
- `kustomization.yaml` - Kustomize конфигурация

## Быстрый старт

### Применить все манифесты

```bash
kubectl apply -k ./k8s
```

### Применить по отдельности

```bash
# Namespace
kubectl apply -f k8s/namespace.yaml

# PostgreSQL
kubectl apply -f k8s/postgres-secret.yaml
kubectl apply -f k8s/postgres-configmap.yaml
kubectl apply -f k8s/postgres-pvc.yaml
kubectl apply -f k8s/postgres-init-configmap.yaml
kubectl apply -f k8s/postgres-deployment.yaml
kubectl apply -f k8s/postgres-service.yaml

# Application
kubectl apply -f k8s/app-secret.yaml
kubectl apply -f k8s/app-configmap.yaml
kubectl apply -f k8s/app-deployment.yaml
kubectl apply -f k8s/app-service.yaml

# Ingress (опционально)
kubectl apply -f k8s/ingress.yaml

# Serial COM Service (опционально)
kubectl apply -f k8s/serial-com-deployment.yaml
kubectl apply -f k8s/serial-com-service.yaml
```

## Проверка статуса

```bash
# Все ресурсы в namespace
kubectl get all -n messenger

# Проверить поды
kubectl get pods -n messenger

# Проверить логи
kubectl logs -f deployment/messenger-app -n messenger

# Проверить сервисы
kubectl get svc -n messenger
```

## Настройка

### Изменить количество реплик

```bash
kubectl scale deployment/messenger-app --replicas=5 -n messenger
```

### Обновить образ

```bash
kubectl set image deployment/messenger-app messenger-app=mymessenger:v2.0.0 -n messenger
```

### Обновить Secrets

```bash
# Создать новый secret
kubectl create secret generic app-secret \
  --from-literal=JWT_KEY=your-new-jwt-key \
  --dry-run=client -o yaml | kubectl apply -f - -n messenger

# Перезапустить deployment для применения изменений
kubectl rollout restart deployment/messenger-app -n messenger
```

## Удаление

```bash
# Удалить все ресурсы
kubectl delete -k ./k8s

# Или удалить namespace (удалит все ресурсы в нем)
kubectl delete namespace messenger
```

## Примечания

1. Убедитесь, что у вас настроен storage class для PVC
2. Измените пароли в secrets перед деплоем в production
3. Настройте ingress в зависимости от вашего кластера
4. Для production рекомендуется использовать внешнюю БД или managed PostgreSQL

