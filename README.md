# Fractal Flame Generator

Консольное приложение для генерации изображений фрактального пламени (Fractal Flame) на основе алгоритма Chaos Game с нелинейными вариациями. Поддерживает однопоточный и многопоточный режимы рендеринга, конфигурацию через CLI и JSON, а также визуальные эффекты (gamma-correction, symmetry).

---

## Выполнение критериев задания
- **Базовая функциональность**: реализован генератор, CLI/JSON конфиг, многопоточность, тесты.
- **Бонус: 5+ трансформаций (+10 баллов)**: реализованы `linear`, `sinusoidal`, `spherical`, `swirl`, `horseshoe`.
- **Бонус: Гамма-коррекция (+10 баллов)**: поддержка флагов `-g/--gamma-correction` и `--gamma` (формула `pow(color, 1/gamma)`).
- **Бонус: Симметрия (+10 баллов)**: поддержка флага `-s/--symmetry-level` (радиальная симметрия N-го порядка).
- **Бонус: Лайки в чате группы (+10 баллов)**: результат скинут в тг группу, лайки получены))
---

## Описание алгоритма

Fractal Flame — это расширение классического алгоритма Iterated Function System (IFS). Основные этапы рендеринга:

### 1. Chaos Game (итеративная генерация точек)
- Начальная точка выбирается случайно в пределах viewport `[-1.5, 1.5] × [-1.5, 1.5]`
- На каждой итерации:
    1. Равновероятно выбирается одна из **affine-трансформаций** (матрица 2×3: `a,b,c,d,e,f` → `x' = ax + by + c`, `y' = dx + ey + f`)
    2. К результату применяется **глобальная смесь нелинейных вариаций** (linear, sinusoidal, spherical, swirl, horseshoe) с весами из конфигурации
    3. Вычисляется структурная окраска (color index): среднее арифметическое текущего color и color выбранной функции

### 2. Warm-up (пропуск первых итераций)
Первые **20 итераций** не учитываются для стабилизации траектории (fixed warm-up).

### 3. Accumulator (гистограмма плотности)
- Точки накапливаются в bins размера `width × height × supersample²` (supersample = 2)
- Для каждого bin хранится:
    - `alpha` (hit count)
    - суммы `R`, `G`, `B` (структурная окраска через color index)
- Точки вне viewport отбрасываются

### 4. Log-Density Tone Mapping
- Яркость: `brightness = log(1 + alpha) / log(1 + max_alpha)` (нормализованная log-плотность)
- Цвет: `RGB = (avg_R, avg_G, avg_B) × brightness` (средний цвет по попаданиям, взвешенный на яркость)
- Опциональная **gamma-correction**: `color_out = pow(color, 1/gamma)` при включении флага `-g`

### 5. Downsample и запись PNG
- Bins даунскейлятся с supersample=2 до итогового разрешения (усреднение)
- Вывод в RGB PNG 8 bpc (альфа-канал = 255)

---

## Сборка и запуск

### Требования
- Go 1.21+

### Сборка
```bash
go build -o fractalflame ./cmd/fractalflame
```

### Базовый запуск
```bash
# Минимальная команда (с дефолтами)
./fractalflame -w 800 -h 600 -o result.png

# С конфигурацией из JSON
./fractalflame --config config.json

# Полная команда с параметрами
./fractalflame -w 1920 -h 1080 -i 100000 -t 4 \
  --seed 5 \
  -f "swirl:1.0,horseshoe:1.0,spherical:0.5,sinusoidal:0.5,linear:0.2" \
  -ap "1,0,0,0,1,0/0.5,0,0.4,0,0.5,-0.3" \
  -s 3 \
  -g --gamma 2.2 \
  -o flame.png
```

---

## Параметры командной строки

| Флаг | Короткий | Тип | По умолчанию | Описание |
|------|----------|-----|--------------|----------|
| `--width` | `-w` | int | 1920 | Ширина изображения в пикселях |
| `--height` | `-h` | int | 1080 | Высота изображения в пикселях |
| `--iteration-count` | `-i` | int | 2500 | Количество итераций (сэмплов) |
| `--output-path` | `-o` | string | result.png | Путь к выходному PNG-файлу |
| `--threads` | `-t` | int | 1 | Количество потоков (≥1) |
| `--seed` | | int64 | 5 | Seed для PRNG (детерминизм) |
| `--functions` | `-f` | string | см. defaults | Строка вариаций: `name:weight,name:weight,...` |
| `--affine-params` | `-ap` | string | см. defaults | Строка affine: `a,b,c,d,e,f/a,b,c,d,e,f/...` |
| `--symmetry-level` | `-s` | int | 1 | Уровень радиальной симметрии (1 = без симметрии) |
| `--gamma-correction` | `-g` | bool | false | Включить gamma-correction |
| `--gamma` | | float | 2.2 | Значение gamma (используется при `-g`) |
| `--config` | | string | - | Путь к JSON-конфигу (опционально) |

**Приоритет конфигов**: CLI > JSON > defaults

---

## Формат JSON-конфигурации

```json
{
  "size": {
    "width": 1920,
    "height": 1080
  },
  "iteration_count": 100000,
  "output_path": "result.png",
  "threads": 4,
  "seed": 42,
  "functions": [
    {"name": "swirl", "weight": 1.0},
    {"name": "horseshoe", "weight": 0.8},
    {"name": "spherical", "weight": 0.5},
    {"name": "sinusoidal", "weight": 0.3},
    {"name": "linear", "weight": 0.2}
  ],
  "affine_params": [
    {"a": 1.0, "b": 0.0, "c": 0.0, "d": 0.0, "e": 1.0, "f": 0.0},
    {"a": 0.5, "b": 0.0, "c": 0.4, "d": 0.0, "e": 0.5, "f": -0.3},
    {"a": 0.3, "b": -0.8, "c": 0.2, "d": 0.8, "e": 0.3, "f": 0.2}
  ],
  "symmetry_level": 3,
  "gamma_correction": true,
  "gamma": 2.2
}
```

### Обязательные требования
- Минимум **4 функции** (functions)
- Минимум **1 affine-трансформация** (affine_params)
- `iteration_count ≥ 1`, `threads ≥ 1`, `width > 0`, `height > 0`

---

## Примеры использования

### 1. Быстрый тест (маленькое изображение)
```bash
./fractalflame -w 800 -h 600 -i 50000 -t 1 -o test.png \
  --seed 5 \
  -f "swirl:1.0,horseshoe:1.0,spherical:0.5,sinusoidal:0.5,linear:0.2" \
  -ap "1,0,0,0,1,0/0.5,0,0.4,0,0.5,-0.3" \
  -s 1
```

### 2. Классика: swirl + spherical с симметрией 3
```bash
./fractalflame -w 800 -h 600 -i 80000 -t 4 -o spherical.png \
  --seed 7 \
  -f "swirl:1.0,spherical:0.8,sinusoidal:0.4,linear:0.2,horseshoe:0.2" \
  -ap "1,0,0,0,1,0/0.5,0,0.4,0,0.5,-0.3/0.3,-0.8,0.2,0.8,0.3,0.2" \
  -s 3 \
  -g --gamma 2.2
```

### 3. Контрастная "звезда" (высокий gamma, symmetry 8)
```bash
./fractalflame -w 1000 -h 1000 -i 220000 -t 4 -o starburst.png \
  --seed 41 \
  -f "swirl:1.0,horseshoe:1.0,spherical:0.25,sinusoidal:0.05,linear:0.05" \
  -ap "0.52,0.10,0.00,-0.10,0.52,0.00/0.38,-0.75,0.25,0.75,0.38,0.00/0.38,0.75,-0.25,-0.75,0.38,0.00" \
  -s 8 \
  -g --gamma 3.2
```

### 4. Многопоточный режим (реальное ускорение на 4 потоках)
```bash
./fractalflame -w 1920 -h 1080 -i 200000 -t 4 -o multi_thread.png \
  --seed 5 \
  -f "swirl:1.0,horseshoe:0.8,spherical:0.6,sinusoidal:0.3,linear:0.1" \
  -ap "1,0,0,0,1,0/0.5,0,0.4,0,0.5,-0.3" \
  -s 1 \
  -g --gamma 2.2
```

---

## Производительность

### Бенчмарки (Apple M4, 10 cores)
Конфигурация: 320×180, 200k итераций, 4 функции, 2 affine

| Threads | Time (ms/op) | Speedup | B/op | allocs/op |
|--------:|-------------:|--------:|-----:|----------:|
| 1 | 10.92 | 1.00× | 10.8 MB | 200014 |
| 2 | 7.36 | 1.48× | 25.6 MB | 200026 |
| 4 | 6.21 | 1.76× | 40.3 MB | 200038 |
| 8 | 8.17 | 1.34× | 69.8 MB | 200062 |

**Вывод**: оптимальное ускорение достигается на 2–4 потоках; деградация на 8 объясняется ростом аллокаций и давлением на GC.

### Запуск бенчмарков
```bash
go test -bench=. -benchmem ./internal/application
```

---

## Тестирование

### Unit-тесты
```bash
# Запуск всех тестов
go test ./...

# С покрытием
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out

# Через Makefile (с проверкой порога 80%)
make coverage
```

**Текущее покрытие**: 80.2% (gate: ≥ 80%)

### Acceptance-тесты
```bash
# Базовая функциональность
sh tests/cases/test_basic_functionality.sh ./fractalflame

# Свойства PNG
sh tests/cases/test_image_properties.sh ./fractalflame

# Многопоточность
sh tests/cases/test_multithreading_performance.sh ./fractalflame
```

---
