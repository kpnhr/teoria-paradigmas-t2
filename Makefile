all: build

build: imperativo oop.jar

imperativo:
	@command -v go >/dev/null 2>&1 || { echo >&2 "go não encontrado. Instale o Go e tente novamente."; exit 1; }
	cd imperativo-golang; go build -o ../imperativo

oop.jar:
	@command -v javac >/dev/null 2>&1 || { echo >&2 "javac não encontrado. Instale o Java JDK (versão 17 ou maior) e tente novamente."; exit 1; }
	cd orientado-a-objetos-java; \
		javac -encoding UTF-8 -d . src/rosetta/*.java src/rosetta/dominio/*.java src/rosetta/json/*.java src/rosetta/testes/*.java; \
		jar cvmf MANIFEST.MF ../oop.jar rosetta/*.class rosetta/**/*.class


dados := dados/historico.json dados/matriz.json dados/oferta.json
run: $(dados) run_funcional run_imperativo run_oop

run_funcional:
	python3 funcional-python/main.py dados/matriz.json dados/oferta.json dados/historico.json
run_imperativo: imperativo
	./imperativo --matriz dados/matriz.json --historico dados/historico.json --oferta dados/oferta.json
run_oop: oop.jar
	java -jar oop.jar dados/matriz.json dados/oferta.json dados/historico.json

bench_all: imperativo oop.jar
	T2_BENCH=1000 python3 funcional-python/main.py dados/matriz.json dados/oferta.json dados/historico.json > bench_funcional.json
	T2_BENCH=1000 ./imperativo --matriz dados/matriz.json --historico dados/historico.json --oferta dados/oferta.json > bench_imperativo.json
	T2_BENCH=1000 java -jar oop.jar dados/matriz.json dados/oferta.json dados/historico.json > bench_oop.json

report_all: bench_funcional.json bench_imperativo.json bench_oop.json
	