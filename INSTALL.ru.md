# Установка Assnetes

[Что такое Assnetes](README.ru.md)

## Что можно установить

| Приложение | Что вы получите | Cozystack | Любой Kubernetes | Свой компьютер |
|---|---|---|---|---|
| Assnetes | Операторы, написанные на языке 1С, в вашем кластере: книги учёта БухОпс, производственный календарь, курсы валют, 1С:Предприятие и 1С-Битрикс | да, в кластере, который создало приложение Kubernetes из состава Cozystack | да, чартами `assnetes-cluster`, `assnetes-flux` и `assnetes-postgres` | с помощью kind |
| Assnetes Handbook | Эта документация в виде сайта | да | да | с помощью kind |
| Assnetes Lab | Пять упражнений в браузере, в которых работает код самого проекта | да | да | с помощью kind |
| Assnetes Workbench | Операторы с работающим примером 1С, документация и упражнения одним заказом | да | нет: ему нужен каталог Cozystack; установите части по отдельности | нет |
| `1сctl` | Командная строка, которая проводит манифесты на языке 1С и ведёт книги учёта | на своём компьютере | на своём компьютере | Linux, macOS, Windows |

Программ фирмы «1С» в Assnetes нет. В примере 1С работает заглушка, которая отвечает так же, как сервер 1С. Настоящую платформу и лицензию на неё вы приносите сами.

## В Cozystack

### Что понадобится

- Cozystack 1.7.1 или новее: начиная с этого релиза `cozypkg` проверяет подпись репозитория.
- Для подключения каталога — права администратора кластера Cozystack и команда `flux`, которую вызывает `cozypkg`. Как её установить, написано в [документации Flux](https://fluxcd.io/flux/installation/#install-the-flux-cli). Чтобы заказать приложение, нужен kubeconfig тенанта или роль `super-admin` в нём. Роли `admin` доступны только приложения из состава Cozystack.
- В том же тенанте — кластер, созданный приложением Kubernetes из состава Cozystack. Операторы получают в нём права администратора, поэтому выделите для них отдельный кластер.
- В этом кластере — около половины процессора и 1 ГиБ памяти для операторов, Flux и CloudNativePG. Примеру 1С нужны ещё половина процессора, 1,5 ГиБ памяти и четыре тома класса хранения по умолчанию.

### Как получить cozypkg

Linux, amd64 (для arm64 замените `amd64` во всех именах):

```bash
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-linux-amd64.tar.gz
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-checksums.txt
sha256sum --check --ignore-missing cozypkg-checksums.txt
tar -xzf cozypkg-linux-amd64.tar.gz cozypkg
sudo install cozypkg /usr/local/bin/
```

macOS на процессоре Apple (для Intel замените `arm64` на `amd64`):

```bash
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-darwin-arm64.tar.gz
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-checksums.txt
shasum -a 256 --check --ignore-missing cozypkg-checksums.txt
tar -xzf cozypkg-darwin-arm64.tar.gz cozypkg
sudo install cozypkg /usr/local/bin/
```

### Администратору: подключить репозиторий

Команда `tap` регистрирует репозиторий, а объект `Package` добавляет его приложения в каталог:

```bash
cozypkg tap oci://ghcr.io/tym83/assnetes/catalog:v0.1.1
kubectl apply -f - <<EOF
apiVersion: cozystack.io/v1alpha1
kind: Package
metadata:
  name: assnetes.apps
spec:
  variant: default
EOF
```

Вместо манифеста можно выполнить `cozypkg add assnetes.apps`. Эта команда спросит, какой вариант выбрать:

```
PackageSource: assnetes.apps
Available variants:
  1. default
Select variant [1]:
```

Вариант один, поэтому достаточно нажать Enter. `cozypkg` 1.8.1 может спросить и о пакетах самого Cozystack, например о `cozystack.keycloak`. К Assnetes они отношения не имеют, а с манифестом такого вопроса не будет.

Приложения готовы к заказу, когда эта команда показывает четыре строки:

```bash
kubectl get applicationdefinitions | grep assnetes
```

После этого API-сервер Cozystack перезапускается, чтобы узнать о новых видах объектов; это занимает до трёх минут. Пока он не закончил, заказ может получить ответ `no matches for kind`. Дождитесь окончания:

```bash
until kubectl api-resources --api-group=apps.cozystack.io 2>/dev/null | grep assnetes; do sleep 5; done
kubectl -n cozy-system rollout status deployment/cozystack-api
```

### Тенанту: заказать операторы

Откройте в панели управления раздел каталога **Kubernetes Distributions**, выберите **Assnetes**, введите имя и укажите в поле `cluster` имя своего кластера Kubernetes. Чтобы увидеть 1С:Бухгалтерию на заглушке, включите `demo`.

То же самое манифестом, для тенанта `example` с кластером `my-cluster`:

```yaml
apiVersion: apps.cozystack.io/v1alpha1
kind: Assnetes
metadata:
  name: demo
  namespace: tenant-example
spec:
  cluster: my-cluster
  demo: true
```

По этому заказу создаются три релиза: Flux, CloudNativePG и операторы. Они готовы через несколько минут:

```bash
kubectl -n tenant-example wait helmrelease -l app.kubernetes.io/instance=assnetes-demo --for=condition=Ready --timeout=10m
```

Kubeconfig вашего кластера лежит в панели управления, на странице кластера. С ним дождитесь, пока запустится пример, и откройте его:

```bash
kubectl -n demo-buhgalteriya wait infobases.xn--80ajopdiccfkc.xn--90a0bg buhgalteriya --for=jsonpath='{.status.Фаза}'=Работает --timeout=10m
kubectl -n demo-buhgalteriya rollout status deployment/buhgalteriya --timeout=5m
kubectl -n demo-buhgalteriya port-forward service/buhgalteriya 8080:8080
```

После этого 1С:Бухгалтерия доступна по адресу http://127.0.0.1:8080/buh/. Дальше можно [завести книгу учёта](#вести-кластер-по-книге-учёта).

Что отключить, если Flux или CloudNativePG в кластере уже есть, написано в [описании настроек](marketplace/repos/assnetes/packages/apps/assnetes/README.md) (на английском).

### Тенанту: заказать документацию и упражнения

```yaml
apiVersion: apps.cozystack.io/v1alpha1
kind: AssnetesLab
metadata:
  name: demo
  namespace: tenant-example
spec:
  host: labs.example.org
```

У `AssnetesHandbook` такие же настройки. Если `host` не задан, упражнения можно открыть, перенаправив порт:

```bash
kubectl -n tenant-example port-forward service/assnetes-lab-demo 8080:80
```

Чтобы перенаправить порт, здесь и дальше нужны права администратора платформы: ролям тенанта это не разрешено.

Они будут доступны по адресу http://127.0.0.1:8080/lab/. `AssnetesWorkbench` заказывает сразу операторы с примером, документацию и упражнения; имя кластера ему тоже указывают в `cluster`.

### Обновить и удалить

Чтобы обновить каталог, администратор выполняет `cozypkg tap` с новой версией. Заказы после этого обновляются сами.

Перед удалением операторов удалите пространства имён своих книг учёта, потому что убирать за ними должен Flux, а он удаляется вместе с заказом. Удалите и производственный календарь: в праздники он запретит удаление. Затем удалите заказ в панели управления или командой

```bash
kubectl -n tenant-example delete assnetes.apps.cozystack.io demo
```

Вместе с заказом удаляются операторы, их вебхуки, Flux, CloudNativePG и пример с его базой данных. Определения ресурсов (CRD), созданные вами объекты этих видов и пустые пространства имён остаются в вашем кластере. Администратор убирает приложения из каталога так:

```bash
cozypkg del assnetes.apps
cozypkg untap assnetes.apps
```

Сначала удалите заказы: после отключения каталога ими уже ничто не управляет.

## В любом Kubernetes

Понадобятся Kubernetes 1.30 или новее, Helm 3.8 или новее и права администратора кластера.

### Общие операторы

```bash
helm install assnetes-flux oci://ghcr.io/tym83/assnetes/charts/assnetes-flux --version 0.1.1 \
  --namespace flux-system --create-namespace --wait --timeout 5m
helm install assnetes oci://ghcr.io/tym83/assnetes/charts/assnetes-cluster --version 0.1.1 \
  --namespace assnetes-system --create-namespace --wait --timeout 5m
```

Если в кластере уже есть Flux 2.7 или новее, пропустите первую команду и включите [feature gate](docs/bukhops.md#requirements), который нужен книгам учёта.

### Вести кластер по книге учёта

Установите `1sctl`, как описано [ниже](#на-своём-компьютере), и скачайте пример:

```bash
curl -fsSL https://github.com/tym83/assnetes/archive/refs/tags/v0.3.0.tar.gz | tar -xz assnetes-0.3.0/examples
cd assnetes-0.3.0/examples/bukhops
```

Откройте книгу, проведите операцию от имени бухгалтера и утвердите её от имени главного бухгалтера. В операции записано, что у витрины две реплики:

```bash
1sctl провести --файл kniga.bsl
1sctl --от-имени lenochka провести --файл bp-000001.bsl
1sctl --от-имени tamara.petrovna учёт утвердить БП-000001 --подразделение Бухгалтерия
```

Не позже чем через минуту в кластере появится Deployment:

```bash
kubectl -n romashka wait deployment vitrina --for=create --timeout=3m
kubectl -n romashka rollout status deployment/vitrina --timeout=3m
```

Измените его в обход книги. Книга покажет расхождение, а Flux вернёт две реплики:

```bash
kubectl -n romashka scale deployment vitrina --replicas=5
kubectl -n romashka wait deployment vitrina --for=jsonpath='{.spec.replicas}'=2 --timeout=3m
1sctl учёт сверка --подразделение Бухгалтерия
```

Отчёт составлен по последней проверке, поэтому сразу после изменения в нём ещё может быть расхождение. Повторите команду через минуту.

Об остальном — сторнировании, закрытых периодах и балансе — рассказывает документ [BukhOps](docs/bukhops.md) (на английском). Чтобы убрать пример, удалите его пространства имён, пока Flux ещё установлен:

```bash
kubectl delete namespace romashka buhgalteriya
```

### 1С:Бухгалтерия на заглушке

Оператору 1С:Предприятия нужен CloudNativePG, а примеру — ноды amd64 и класс хранения по умолчанию:

```bash
helm install assnetes-postgres oci://ghcr.io/tym83/assnetes/charts/assnetes-postgres --version 0.1.1 \
  --namespace cnpg-system --create-namespace --wait --timeout 5m
helm upgrade --install assnetes oci://ghcr.io/tym83/assnetes/charts/assnetes-cluster --version 0.1.1 \
  --namespace assnetes-system --create-namespace --set enterprise=true --set demo=true --wait --timeout 5m
kubectl -n demo-buhgalteriya wait infobases.xn--80ajopdiccfkc.xn--90a0bg buhgalteriya --for=jsonpath='{.status.Фаза}'=Работает --timeout=10m
kubectl -n demo-buhgalteriya wait deployment buhgalteriya --for=create --timeout=2m
kubectl -n demo-buhgalteriya rollout status deployment/buhgalteriya --timeout=5m
kubectl -n demo-buhgalteriya port-forward service/buhgalteriya 8080:8080
```

После этого 1С:Бухгалтерия доступна по адресу http://127.0.0.1:8080/buh/.

### Документация и упражнения

```bash
helm install assnetes-handbook oci://ghcr.io/tym83/assnetes/charts/assnetes-handbook --version 0.1.1 \
  --namespace assnetes-docs --create-namespace --wait
helm install assnetes-lab oci://ghcr.io/tym83/assnetes/charts/assnetes-lab --version 0.1.1 \
  --namespace assnetes-docs --wait
kubectl -n assnetes-docs port-forward service/assnetes-lab 8080:80
```

После этого упражнения доступны по адресу http://127.0.0.1:8080/lab/. Документация открывается так же, через `service/assnetes-handbook`, по пути `/handbook/`.

### Удалить

Сначала удалите операторы, затем то, что им нужно для работы:

```bash
helm uninstall assnetes --namespace assnetes-system --wait
helm uninstall assnetes-postgres --namespace cnpg-system --wait
helm uninstall assnetes-flux --namespace flux-system --wait
helm uninstall assnetes-handbook assnetes-lab --namespace assnetes-docs --wait
```

Определения ресурсов и пространства имён остаются.

## На своём компьютере

С помощью [kind](https://kind.sigs.k8s.io) можно создать локальный кластер, в котором команды из предыдущего раздела работают без изменений:

```bash
kind create cluster --name assnetes --image kindest/node:v1.34.11
```

Файл `1сctl` в релизах называется `1sctl`, латинскими буквами. Linux, amd64 (для arm64 замените `amd64` во всех именах):

```bash
curl -fsSLO https://github.com/tym83/assnetes/releases/download/v0.3.0/1sctl-linux-amd64
curl -fsSLO https://github.com/tym83/assnetes/releases/download/v0.3.0/SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS
sudo install 1sctl-linux-amd64 /usr/local/bin/1sctl
```

macOS на процессоре Apple (для Intel замените `arm64` на `amd64`):

```bash
curl -fsSLO https://github.com/tym83/assnetes/releases/download/v0.3.0/1sctl-darwin-arm64
curl -fsSLO https://github.com/tym83/assnetes/releases/download/v0.3.0/SHA256SUMS
shasum -a 256 --check --ignore-missing SHA256SUMS
sudo install 1sctl-darwin-arm64 /usr/local/bin/1sctl
```

Для Windows в релизе есть `1sctl-windows-amd64.exe`. Как и `kubectl`, `1sctl` работает с текущим контекстом из kubeconfig.

## Если что-то не работает

**Установка останавливается с сообщением «the operator of 1C:Enterprise needs CloudNativePG».** В кластере нет CloudNativePG, а без него оператор не запустится. Сначала установите `assnetes-postgres`, как описано в разделе [«1С:Бухгалтерия на заглушке»](#1сбухгалтерия-на-заглушке), или не задавайте `enterprise=true`. В Cozystack оставьте `postgres` включённым.

**Утверждённая операция не доходит до кластера.** Спросите у книги:

```bash
1sctl учёт сверка --подразделение Бухгалтерия
```

Если она отвечает «Flux не установлен», в кластере нет Flux 2.7 или новее. Установите `assnetes-flux`, а в Cozystack включите `flux`.

**На любое изменение приходит отказ «Изменения запрещены производственным календарём».** В кластере создан производственный календарь, и сегодня он не разрешает изменений: сейчас выходной, праздник, обед или последние дни перед новогодними или майскими праздниками. Отказ получают и Helm, и Cozystack, поэтому обновление и удаление заказа тоже ждут. Чтобы внести одно изменение, напишите служебную записку с причиной на пространстве имён или на самом объекте:

```bash
kubectl annotate namespace my-namespace 'xn--80ajopdiccfkc.xn--90a0bg/sluzhebnaya-zapiska=the client is waiting'
```

Чтобы снять запрет, удалите календарь, это разрешено всегда. Через несколько минут Cozystack повторит попытку сам:

```bash
kubectl delete productioncalendars.xn--80ajopdiccfkc.xn--90a0bg --all
```

**Не удаляется книга учёта или операция.** Книга запрещает это, как того требует закон о бухгалтерском учёте. Ошибку исправляют сторнированием, командой `1sctl учёт сторно`. Книгу, которую вы завели только для пробы, удаляйте вместе с её пространством имён.

**Пространство имён книги остаётся в состоянии `Terminating`.** Flux удалили раньше, и его объект `Kustomization` ждёт, пока он вернётся. Установите `assnetes-flux` ещё раз или уберите финализатор вручную. Для примера из этой инструкции:

```bash
kubectl -n buhgalteriya patch kustomizations.kustomize.toolkit.fluxcd.io osnovnaya --type=merge -p '{"metadata":{"finalizers":null}}'
```

Тогда и то, что запустила книга, здесь это пространство имён `romashka`, придётся удалить вручную.

**`kubectl get publications` ничего не показывает, хотя 1С опубликована.** У CloudNativePG есть вид с таким же именем, и `kubectl` выбирает его. Укажите полное имя:

```bash
kubectl get publications.xn--80ajopdiccfkc.xn--90a0bg -A
```
