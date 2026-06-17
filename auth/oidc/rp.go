package oidc

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"net/url"

	"golang.org/x/oauth2"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/zitadel/oidc/v3/pkg/client/rp"
	httphelper "github.com/zitadel/oidc/v3/pkg/http"
)

type RelyingParty = rp.RelyingParty
type AuthURLOpt = rp.AuthURLOpt
type URLParamOpt = rp.URLParamOpt

type IBaseRelyingParty interface {
	rp.RelyingParty
	JarSigner() jose.Signer
}

type BaseRelyingPartyConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scopes       []string

	CustomDiscoveryUrl string
	CookieHandler      *httphelper.CookieHandler
	HTTPClient         *http.Client
	Logger             *slog.Logger
	AuthStyle          oauth2.AuthStyle

	UsePKCE              bool
	UsePKCEFromDiscovery bool

	ErrorHandler                rp.ErrorHandler
	UnauthorizedHandler         rp.UnauthorizedHandler
	VerifierOpts                []rp.VerifierOption
	UseSigningAlgsFromDiscovery bool

	JWTProfileSigner rp.SignerFromKey

	JARSigner rp.SignerFromKey
}

type BaseRelyingParty struct {
	rp.RelyingParty
	Config    BaseRelyingPartyConfig
	jarSigner jose.Signer
}

func NewRelyingPartyOIDC(ctx context.Context, config BaseRelyingPartyConfig) (rp.RelyingParty, error) {
	options := make([]rp.Option, 0)

	// Mapping options
	if config.CustomDiscoveryUrl != "" {
		options = append(options, rp.WithCustomDiscoveryUrl(config.CustomDiscoveryUrl))
	}

	if config.CookieHandler != nil {
		if config.UsePKCE {
			options = append(options, rp.WithPKCE(config.CookieHandler))
		} else if config.UsePKCEFromDiscovery {
			options = append(options, rp.WithPKCEFromDiscovery(config.CookieHandler))
		} else {
			options = append(options, rp.WithCookieHandler(config.CookieHandler))
		}
	}

	if config.HTTPClient != nil {
		options = append(options, rp.WithHTTPClient(config.HTTPClient))
	}
	if config.Logger != nil {
		options = append(options, rp.WithLogger(config.Logger))
	}
	if config.ErrorHandler != nil {
		options = append(options, rp.WithErrorHandler(config.ErrorHandler))
	}
	if config.UnauthorizedHandler != nil {
		options = append(options, rp.WithUnauthorizedHandler(config.UnauthorizedHandler))
	}
	if config.AuthStyle != 0 {
		options = append(options, rp.WithAuthStyle(config.AuthStyle))
	}
	if len(config.VerifierOpts) > 0 {
		options = append(options, rp.WithVerifierOpts(config.VerifierOpts...))
	}
	if config.UseSigningAlgsFromDiscovery {
		options = append(options, rp.WithSigningAlgsFromDiscovery())
	}
	if config.JWTProfileSigner != nil {
		options = append(options, rp.WithJWTProfile(config.JWTProfileSigner))
	}

	options = append(options, rp.WithVerifierOpts(rp.WithSupportedSigningAlgorithms(string(jose.EdDSA))))

	relParty, err := rp.NewRelyingPartyOIDC(
		ctx,
		config.Issuer,
		config.ClientID,
		config.ClientSecret,
		config.RedirectURI,
		config.Scopes,
		options...,
	)

	if err != nil {
		return nil, err
	}

	return relParty, nil
}

func NewBaseRelyingParty(ctx context.Context, config BaseRelyingPartyConfig) (IBaseRelyingParty, error) {
	relParty, err := NewRelyingPartyOIDC(ctx, config)
	if err != nil {
		return nil, err
	}

	if config.JARSigner != nil {
		jarSigner, err := config.JARSigner()
		if err != nil {
			return nil, err
		}
		return &BaseRelyingParty{
			RelyingParty: relParty,
			Config:       config,
			jarSigner:    jarSigner,
		}, nil
	}

	return &BaseRelyingParty{
		RelyingParty: relParty,
		Config:       config,
	}, nil
}

func (b *BaseRelyingParty) JarSigner() jose.Signer {
	return b.jarSigner
}

func AuthURL(state string, rp IBaseRelyingParty, opts ...AuthURLOpt) string {
	authOpts := make([]oauth2.AuthCodeOption, 0)
	for _, opt := range opts {
		authOpts = append(authOpts, opt()...)
	}

	authURL := rp.OAuthConfig().AuthCodeURL(state, authOpts...)

	if rp.JarSigner() == nil {
		return authURL
	}

	u, err := url.Parse(authURL)
	if err != nil {
		return authURL
	}

	params := u.Query()
	claims := make(map[string]interface{})
	for k, v := range params {
		if len(v) > 0 {
			claims[k] = v[0]
		}
	}

	now := time.Now()
	claims["iss"] = rp.OAuthConfig().ClientID
	claims["aud"] = rp.Issuer()
	claims["nbf"] = now.Unix()                      // Token không có hiệu lực trước thời điểm này
	claims["exp"] = now.Add(5 * time.Minute).Unix() // Token hết hạn sau 5 phút

	token, err := jwt.Signed(rp.JarSigner()).Claims(claims).Serialize()
	if err != nil {
		return authURL
	}

	newParams := url.Values{}
	newParams.Set("client_id", rp.OAuthConfig().ClientID)
	newParams.Set("request", token)

	u.RawQuery = newParams.Encode()
	return u.String()
}

type StateFromRequest func(r *http.Request) string

func CustomAuthURLHandler(stateFn StateFromRequest, brp IBaseRelyingParty, urlParam ...URLParamOpt) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var state string
		if stateFn != nil {
			state = stateFn(r)
		}

		opts := make([]AuthURLOpt, len(urlParam))
		for i, p := range urlParam {
			opts[i] = AuthURLOpt(p)
		}

		if brp.CookieHandler() != nil {
			var err error
			if brp.CookieHandler().IsRequestAware() {
				err = brp.CookieHandler().SetRequestAwareCookie(r, w, "state", state)
			} else {
				err = brp.CookieHandler().SetCookie(w, "state", state)
			}

			if err != nil {
				brp.ErrorHandler()(w, r, "failed to set state cookie", err.Error(), state)
				return
			}
		}

		if brp.IsPKCE() {
			var codeChallenge string
			var err error
			if brp.CookieHandler().IsRequestAware() {
				codeChallenge, err = rp.GenerateAndStoreCodeChallengeWithRequest(r, w, brp)
			} else {
				codeChallenge, err = rp.GenerateAndStoreCodeChallenge(w, brp)
			}

			if err != nil {
				brp.ErrorHandler()(w, r, "failed to create code challenge", err.Error(), state)
				return
			}
			opts = append(opts, rp.WithCodeChallenge(codeChallenge))
		}

		http.Redirect(w, r, AuthURL(state, brp, opts...), http.StatusFound)
	}
}
