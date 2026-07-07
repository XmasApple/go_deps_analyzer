# go_deps_analyzer

CLI-инструмент для анализа зависимостей Go-модуля в Git-репозитории.

Выполнен в качестве тестового задания МТС х ФПМИ

## Запуск

Клонирование репозитория
```bash
git clone <your-repo-url>
cd go_deps_analyzer
```
Сборка
```bash
make build
# или
go build -o go_deps_analyzer ./cmd/...
```
Запуск
```bash
# Запуск для удалённого репозитория
./go_deps_analyzer https://github.com/gin-gonic/gin.git

# Запуск для локального репозитория
./go_deps_analyzer ./path/to/local/repo
```

## Входные данные

| Параметр                                | Описание                                         | Примеры                                                |
|-----------------------------------------|--------------------------------------------------|--------------------------------------------------------|
| `<git-repo-url-or-path>` (обязательный) | Адрес Git-репозитория или путь к локальной папке | `https://github.com/gin-gonic/gin.git`, `./my-project` |

Программа принимает ровно один аргумент — адрес репозитория или путь к директории, содержащей `go.mod`.

## Результат

На stdout выводится:

- **Имя модуля** — из директивы `module` в `go.mod`
- **Версия Go** — из директивы `go` в `go.mod`
- **Список зависимостей** с доступными обновлениями:
  - Путь модуля
  - Текущая версия
  - Актуальная версия
  - Метка `(indirect)` для непрямых зависимостей

Если все зависимости актуальны — выводится сообщение об этом.

### Пример вывода
```bash
./go_deps_analyzer https://github.com/gin-gonic/gin                
=== Go Module Dependency Analysis ===

Module:    github.com/gin-gonic/gin
Go Version: 1.25.0


=== Updatable Dependencies ===
#     Path                                     Current         Latest         
--------------------------------------------------------------------------------
1     github.com/bytedance/sonic               v1.15.0         v1.15.2        
2     github.com/gin-contrib/sse               v1.1.0          v1.1.1         
3     github.com/mattn/go-isatty               v0.0.20         v0.0.22        
4     github.com/pelletier/go-toml/v2          v2.2.4          v2.4.3         
5     go.mongodb.org/mongo-driver/v2           v2.5.0          v2.7.0         
6     golang.org/x/net                         v0.55.0         v0.56.0        
7     github.com/bytedance/gopkg               v0.1.3          v0.1.4         
8     github.com/bytedance/sonic/loader        v0.5.0          v0.5.1         
9     github.com/cloudwego/base64x             v0.1.6          v0.1.7         
10    github.com/klauspost/cpuid/v2            v2.3.0          v2.4.0         
11    golang.org/x/arch                        v0.25.0         v0.28.0        
12    golang.org/x/crypto                      v0.52.0         v0.53.0        
13    golang.org/x/sys                         v0.45.0         v0.46.0        
14    golang.org/x/text                        v0.37.0         v0.39.0  
```

## Структура проекта

```
cmd/main.go       # Точка входа
types/types.go    # Общие типы данных
repo/repo.go      # Клонирование репозитория
modparse/mod.go   # Парсинг go.mod
deps/deps.go      # Проверка актуальности версий
output/output.go  # Форматирование вывода