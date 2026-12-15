# AWS Cost Simulator

CLI em Go para consultar preços públicos da AWS e calcular uma estimativa de custo com base no tempo de utilização de recursos.

Atualmente, o projeto disponibiliza o cálculo de instâncias EC2 sob demanda.

## Pré-requisitos

- Go 1.27 ou superior
- Credenciais AWS configuradas localmente
- Permissão para usar a AWS Price List API

A AWS Pricing API utiliza a região `us-east-1` no cliente configurado pelo projeto.

Configure suas credenciais por meio de variáveis de ambiente:

```bash
export AWS_ACCESS_KEY_ID="sua-access-key"
export AWS_SECRET_ACCESS_KEY="sua-secret-key"
export AWS_REGION="us-east-1"
```

Também é possível usar perfis configurados no AWS CLI:

```bash
aws configure
```

## Instalação

Clone o projeto e baixe suas dependências:

```bash
git clone https://github.com/TechAbraao/aws-cost-simulator.git
cd aws-cost-simulator
go mod tidy
```

## Execução

Execute o simulador sem criar um binário:

```bash
go run . ec2 <tipo-da-instancia> <horas>
```

Exemplo:

```bash
go run . ec2 m5.large 10
```

Saída ilustrativa:

```text
*==================================*
*      AWS PRICING SIMULATOR        *
*==================================*

* Instância: m5.large
* Tempo utilizado: 10.00 horas
* Taxa: US$ 0.188000 por hora

--------------------------------

* Custo estimado: US$ 1.880000
```

Para ver a ajuda:

```bash
go run . --help
go run . ec2 --help
```

Para compilar o executável:

```bash
go build -o bin/aws-cost .
./bin/aws-cost ec2 m5.large 10
```

## Como funciona

1. O comando Cobra recebe o tipo da instância e a quantidade de horas.
2. O cliente AWS consulta a Pricing API usando o código `AmazonEC2`.
3. Os resultados JSON são convertidos pela estrutura definida em `internal/schemas`.
4. O sistema obtém o preço por hora encontrado em `terms.OnDemand`.
5. O custo estimado é calculado por:

```text
custo estimado = preço por hora × horas utilizadas
```

## Limitações atuais

- A consulta EC2 usa como filtro apenas `instanceType`.
- Não existem filtros ainda para região, sistema operacional, licença, tenancy ou software pré-instalada.
- A consulta pode retornar diferentes combinações de preço.
- Os valores são apresentados em dólares americanos sem considerar impostos, créditos ou descontos.

Antes de usar em produção, filtre uma combinação específica e use um tipo decimal adequado para valores monetários.

## Dependências principais

- [AWS SDK for Go v2](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2)
- [Cobra](https://cobra.dev/)