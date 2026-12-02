JAVA_FONTES := $(wildcard orientado-a-objetos-java/src/rosetta/*.java orientado-a-objetos-java/src/rosetta/*/*.java)
GO_FONTES := $(wildcard imperativo-golang/*.go) imperativo-golang/go.mod

.PHONY: all build run test bench clean run_funcional run_imperativo run_oop

all: build

build: imperativo oop.jar

imperativo: $(GO_FONTES)
	@command -v go >/dev/null 2>&1 || { echo >&2 "go não encontrado. Instale o Go e tente novamente."; exit 1; }
	cd imperativo-golang && go build -o ../imperativo

oop.jar: $(JAVA_FONTES) orientado-a-objetos-java/MANIFEST.MF
	@command -v javac >/dev/null 2>&1 || { echo >&2 "javac não encontrado. Instale o Java JDK (versão 17 ou maior) e tente novamente."; exit 1; }
	cd orientado-a-objetos-java && \
		javac -encoding UTF-8 -d . src/rosetta/*.java src/rosetta/dominio/*.java src/rosetta/json/*.java src/rosetta/testes/*.java && \
		jar cvmf MANIFEST.MF ../oop.jar rosetta/*.class rosetta/*/*.class

# Um comando: compila as três, roda os cinco casos em cada uma e compara com saidas_esperadas.json.
test: build
	python3 testar.py

# Mede as três (frio e quente) com o mesmo procedimento. Veja medicao/README.md.
bench: build
	python3 medicao/executar_medicoes.py

run: run_funcional run_imperativo run_oop

run_funcional:
	python3 funcional-python/main.py dados/matriz.json dados/oferta.json dados/historico.json
run_imperativo: imperativo
	./imperativo --matriz dados/matriz.json --historico dados/historico.json --ofertas dados/oferta.json
run_oop: oop.jar
	java -jar oop.jar dados/matriz.json dados/oferta.json dados/historico.json

clean:
	rm -rf imperativo oop.jar orientado-a-objetos-java/rosetta
