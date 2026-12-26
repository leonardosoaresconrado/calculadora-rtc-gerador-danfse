package service

import (
	"context"
	"os"
	"strings"
	"testing"

	"danfse-service/internal/domain/enums"
	"danfse-service/internal/domain/presentation"
)

func apresentarArquivo(t *testing.T, nome string, trocas ...string) presentation.DocumentoDanfse {
	t.Helper()
	xmlData, err := os.ReadFile("testdata/" + nome)
	if err != nil {
		t.Fatal(err)
	}
	texto := strings.NewReplacer(trocas...).Replace(string(xmlData))
	nota, err := NovoServicoPreparacaoDanfse(stubResolverMunicipio).Executar(context.Background(), []byte(texto), enums.VALIDA)
	if err != nil {
		t.Fatal(err)
	}
	return NovoServicoApresentacaoDanfse().Apresentar(nota)
}

func conferir(t *testing.T, campos map[string][2]string) {
	t.Helper()
	for nome, par := range campos {
		if par[0] != par[1] {
			t.Errorf("%s: obteve %q, esperado %q", nome, par[0], par[1])
		}
	}
}

func TestLeiaute102_Simples(t *testing.T) {
	doc := apresentarArquivo(t, "nfse-1.02-simples.xml")
	conferir(t, map[string][2]string{
		"finalidade":         {doc.Acesso.Finalidade, "NFS-e regular"},
		"ambiente gerador":   {doc.Cabecalho.AmbienteGerador, "Sistema Nacional da NFS-e"},
		"destinatário":       {doc.Partes.Destinatario.MensagemSupressao, "O DESTINATÁRIO É O PRÓPRIO TOMADOR/ADQUIRENTE DA OPERAÇÃO"},
		"líquido + IBS/CBS":  {doc.Totais.ValorLiquidoIBSCBS, "R$ 0,10"},
		"linha dos tributos": {doc.InformacoesComplementares.LinhaTributos, "Alíquota no Simples Nacional: 6,00%"},
		"receita bruta":      {doc.SimplesNacional.ReceitaBruta, "-"},
	})
	if !doc.SimplesNacional.Visivel || doc.SimplesNacional.ExibirTributos {
		t.Errorf("optante sem tributos apurados: bloco = %+v", doc.SimplesNacional)
	}
}

func TestLeiaute102_Completa(t *testing.T) {
	doc := apresentarArquivo(t, "nfse-1.02-completa.xml")
	conferir(t, map[string][2]string{
		"destinatário":                              {doc.Partes.Destinatario.Nome, "DESTINATÁRIO FICTÍCIO"},
		"município destinatário":                    {doc.Partes.Destinatario.MunicipioUF, "São Paulo / SP"},
		"município exterior":                        {doc.Partes.Intermediario.MunicipioUF, "Lisboa / PT"},
		"código postal exterior":                    {doc.Partes.Intermediario.CodigoIBGECEP, "1000-001"},
		"regime IBS/CBS":                            {doc.Partes.Emitente.RegimeApuracaoIBSCBSSN, "1 - IBS e CBS apurados pelo SN"},
		"atividade SN":                              {doc.Servico.AtividadeSN, "07"},
		"ajustes ISSQN":                             {doc.Tributacoes.Municipal.TotalDeducoes, "R$ 150,00"},
		"CST / cClassTrib":                          {doc.Tributacoes.IBSCBS.CSTcClassTrib, "200 / 200001"},
		"ajustes IBS/CBS (30+41+70-200, sem sinal)": {doc.Tributacoes.IBSCBS.ExclusoesReducoesBC, "R$ 59,00"},
		"receita bruta":                             {doc.SimplesNacional.ReceitaBruta, "R$ 180.000,00"},
		"alíquota IBS SN":                           {doc.SimplesNacional.AliqIBS, "0,21%"},
		"valor IBS SN":                              {doc.SimplesNacional.ValorIBS, "R$ 2,10"},
		"alíquota CBS SN":                           {doc.SimplesNacional.AliqCBS, "0,88%"},
		"valor CBS SN":                              {doc.SimplesNacional.ValorCBS, "R$ 8,80"},
		"líquido + IBS/CBS":                         {doc.Totais.ValorLiquidoIBSCBS, "R$ 933,14"},
		"informações complementares": {doc.InformacoesComplementares.Conteudo,
			"Inf. Cont.: Observação do prestador | Inf. Obra - CIB: CIB12345 | Insc. Imob.: IMOB-9 | " +
				"Inf. Imóvel - CIB: CIB98765 | Inf. Imóvel - CEP: 01.004-000 | Inf. A. T. Mun.: Informação do município | " +
				"Totais aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 10,00; Estaduais: R$ 0,00; Municipais: R$ 41,00;"},
	})
}

func TestLeiaute102_NaoOptanteNaoTemBlocoDoSimples(t *testing.T) {
	doc := apresentarArquivo(t, "nfse-1.02-completa.xml", "<opSimpNac>3<", "<opSimpNac>1<")
	if doc.SimplesNacional.Visivel {
		t.Error("não optante não deveria ter o bloco do Simples Nacional")
	}
}

func TestLeiaute102_ItemNoventaENoveOcultaMunicipio(t *testing.T) {
	if doc := apresentarArquivo(t, "nfse-1.02-completa.xml", "070202", "990301"); !doc.Cabecalho.OcultarMunicipio {
		t.Error("código nacional iniciado em 99 deveria ocultar o município no cabeçalho")
	}
	if doc := apresentarArquivo(t, "nfse-1.02-completa.xml"); doc.Cabecalho.OcultarMunicipio {
		t.Error("código nacional comum não deveria ocultar o município")
	}
}
