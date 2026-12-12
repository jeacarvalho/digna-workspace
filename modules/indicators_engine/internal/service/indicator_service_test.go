package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/providentia/digna/indicators_engine/internal/domain"
)

// fakeSelicRepo conta as chamadas externas (para verificar o TTL de 24h).
type fakeSelicRepo struct {
	chamadas int
	ind      domain.Indicator
	err      error
}

func (f *fakeSelicRepo) BuscarTaxaSELIC(context.Context) (domain.Indicator, error) {
	f.chamadas++
	return f.ind, f.err
}

// fakeCache simula o cache: Salvar passa a valer nas leituras seguintes.
type fakeCache struct {
	guardado  *domain.Indicator
	salvagens int
	errObter  error
	errSalvar error
}

func (f *fakeCache) Obter(context.Context) (*domain.Indicator, error) {
	if f.errObter != nil {
		return nil, f.errObter
	}
	if f.guardado == nil {
		return nil, nil
	}
	ind := *f.guardado
	return &ind, nil
}

func (f *fakeCache) Salvar(_ context.Context, ind domain.Indicator) error {
	if f.errSalvar != nil {
		return f.errSalvar
	}
	f.salvagens++
	f.guardado = &ind
	return nil
}

func indicadorFresco() domain.Indicator {
	return domain.Indicator{
		TaxaCentesimos: 1375,
		DataReferencia: "27/01/2027",
		ColetadoEm:     time.Now().Unix(),
		Fonte:          domain.FonteBCBSGS,
	}
}

func indicadorExpirado() domain.Indicator {
	ind := indicadorFresco()
	ind.ColetadoEm = time.Now().Unix() - 25*60*60 // 25h atrás: fora do TTL de 24h
	return ind
}

func TestGetSelic_CacheFrescoNaoChamaFonteExterna(t *testing.T) {
	repo := &fakeSelicRepo{ind: indicadorFresco()}
	cache := &fakeCache{guardado: func() *domain.Indicator { i := indicadorFresco(); return &i }()}

	ind, texto, err := NewIndicatorService(repo, cache).GetSelic(context.Background())
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if repo.chamadas != 0 {
		t.Errorf("cache fresco não deveria disparar chamada HTTP, chamadas = %d", repo.chamadas)
	}
	if ind.TaxaCentesimos != 1375 {
		t.Errorf("TaxaCentesimos = %d, esperado 1375", ind.TaxaCentesimos)
	}
	if texto != domain.Interpretar(ind) {
		t.Errorf("texto deveria ser a interpretação padrão: %q", texto)
	}
}

func TestGetSelic_SegundaChamadaDentroDoTTLNaoChamaFonte(t *testing.T) {
	repo := &fakeSelicRepo{ind: indicadorFresco()}
	cache := &fakeCache{}
	svc := NewIndicatorService(repo, cache)
	ctx := context.Background()

	if _, _, err := svc.GetSelic(ctx); err != nil {
		t.Fatalf("primeira chamada falhou: %v", err)
	}
	if _, _, err := svc.GetSelic(ctx); err != nil {
		t.Fatalf("segunda chamada falhou: %v", err)
	}
	if repo.chamadas != 1 {
		t.Errorf("segunda chamada dentro do TTL de 24h não deveria disparar nova chamada HTTP, chamadas = %d", repo.chamadas)
	}
	if cache.salvagens != 1 {
		t.Errorf("cache deveria ser salvo só na primeira chamada, salvagens = %d", cache.salvagens)
	}
}

func TestGetSelic_CacheExpiradoColetaDeNovo(t *testing.T) {
	novo := indicadorFresco()
	novo.TaxaCentesimos = 1400
	repo := &fakeSelicRepo{ind: novo}
	cache := &fakeCache{guardado: func() *domain.Indicator { i := indicadorExpirado(); return &i }()}

	ind, texto, err := NewIndicatorService(repo, cache).GetSelic(context.Background())
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if repo.chamadas != 1 {
		t.Errorf("cache expirado deveria coletar de novo, chamadas = %d", repo.chamadas)
	}
	if ind.TaxaCentesimos != 1400 {
		t.Errorf("deveria devolver o valor novo, got %d", ind.TaxaCentesimos)
	}
	if !strings.Contains(texto, "14,00") {
		t.Errorf("texto deveria refletir o valor novo: %q", texto)
	}
}

func TestGetSelic_CacheAusenteColeta(t *testing.T) {
	repo := &fakeSelicRepo{ind: indicadorFresco()}
	cache := &fakeCache{}

	ind, _, err := NewIndicatorService(repo, cache).GetSelic(context.Background())
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if repo.chamadas != 1 {
		t.Errorf("sem cache deveria coletar, chamadas = %d", repo.chamadas)
	}
	if ind.TaxaCentesimos != 1375 {
		t.Errorf("TaxaCentesimos = %d, esperado 1375", ind.TaxaCentesimos)
	}
}

func TestGetSelic_FalhaDeRedeComCacheDevolveCacheComAviso(t *testing.T) {
	repo := &fakeSelicRepo{err: errors.New("conexão recusada")}
	cache := &fakeCache{guardado: func() *domain.Indicator { i := indicadorExpirado(); return &i }()}

	ind, texto, err := NewIndicatorService(repo, cache).GetSelic(context.Background())
	if err != nil {
		t.Fatalf("com cache disponível, falha de rede deveria cair no cache: %v", err)
	}
	if ind.TaxaCentesimos != 1375 {
		t.Errorf("deveria devolver o valor em cache, got %d", ind.TaxaCentesimos)
	}
	if !strings.Contains(texto, "pode estar desatualizado") {
		t.Errorf("texto deveria avisar sobre possível desatualização: %q", texto)
	}
	if !strings.Contains(texto, "27/01/2027") {
		t.Errorf("texto deveria citar a data real do dado: %q", texto)
	}
}

func TestGetSelic_FalhaDeRedeSemCacheRetornaErroExplicito(t *testing.T) {
	repo := &fakeSelicRepo{err: errors.New("conexão recusada")}
	cache := &fakeCache{}

	ind, texto, err := NewIndicatorService(repo, cache).GetSelic(context.Background())
	if err == nil {
		t.Fatal("sem cache nenhum, falha de rede deveria ser erro explícito, nunca valor inventado")
	}
	if !strings.Contains(err.Error(), "sem cache disponível") {
		t.Errorf("erro deveria indicar ausência de cache: %q", err.Error())
	}
	if ind != (domain.Indicator{}) || texto != "" {
		t.Errorf("erro deveria vir sem valor nem texto, got %+v %q", ind, texto)
	}
}

func TestGetSelic_ErrosDeCacheSaoExplicitos(t *testing.T) {
	t.Run("falha lendo o cache", func(t *testing.T) {
		repo := &fakeSelicRepo{}
		cache := &fakeCache{errObter: errors.New("arquivo corrompido")}

		if _, _, err := NewIndicatorService(repo, cache).GetSelic(context.Background()); err == nil {
			t.Fatal("falha de leitura do cache deveria ser erro explícito")
		}
	})

	t.Run("falha salvando o cache", func(t *testing.T) {
		repo := &fakeSelicRepo{ind: indicadorFresco()}
		cache := &fakeCache{errSalvar: errors.New("disco cheio")}

		if _, _, err := NewIndicatorService(repo, cache).GetSelic(context.Background()); err == nil {
			t.Fatal("falha de gravação do cache deveria ser erro explícito")
		}
	})
}
