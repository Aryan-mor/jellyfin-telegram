package seerrapi

import "github.com/Aryan-mor/kino/internal/tmdb"

// resultDTO is Seerr's MovieResult or TvResult.
type resultDTO struct {
	ID               int       `json:"id"`
	MediaType        MediaType `json:"mediaType"`
	Title            string    `json:"title,omitempty"`
	OriginalTitle    string    `json:"originalTitle,omitempty"`
	ReleaseDate      string    `json:"releaseDate,omitempty"`
	Name             string    `json:"name,omitempty"`
	OriginalName     string    `json:"originalName,omitempty"`
	FirstAirDate     string    `json:"firstAirDate,omitempty"`
	OriginCountry    []string  `json:"originCountry,omitempty"`
	OriginalLanguage string    `json:"originalLanguage"`
	Overview         string    `json:"overview"`
	Popularity       float64   `json:"popularity"`
	VoteAverage      float64   `json:"voteAverage"`
	VoteCount        int       `json:"voteCount"`
	GenreIDs         []int     `json:"genreIds"`
	PosterPath       *string   `json:"posterPath"`
	BackdropPath     *string   `json:"backdropPath"`
	Adult            bool      `json:"adult"`
	Video            bool      `json:"video"`
	MediaInfo        *mediaDTO `json:"mediaInfo,omitempty"`
}

type pageDTO struct {
	Page         int         `json:"page"`
	TotalPages   int         `json:"totalPages"`
	TotalResults int         `json:"totalResults"`
	Results      []resultDTO `json:"results"`
}

// optional is null for an empty text, as the pictures of a title are in Seerr.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

// numbers makes a list that is never null.
func numbers(list []int) []int {
	if list == nil {
		return []int{}
	}
	return list
}

func resultOf(e tmdb.Entry, info *mediaDTO) resultDTO {
	return resultDTO{
		ID: e.ID, MediaType: typeOf(e.Series()), Title: e.Title, OriginalTitle: e.OriginalTitle, ReleaseDate: e.ReleaseDate,
		Name: e.Name, OriginalName: e.OriginalName, FirstAirDate: e.FirstAirDate, OriginCountry: e.OriginCountry,
		OriginalLanguage: e.OriginalLanguage, Overview: e.Overview, Popularity: e.Popularity, VoteAverage: e.Rating,
		VoteCount: e.Votes, GenreIDs: numbers(e.GenreIDs), PosterPath: optional(e.Poster), BackdropPath: optional(e.Backdrop),
		Adult: e.Adult, Video: e.Video, MediaInfo: info,
	}
}

type namedDTO struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	LogoPath      *string `json:"logoPath,omitempty"`
	OriginCountry string  `json:"originCountry,omitempty"`
}

func namedOf(list []tmdb.Named) []namedDTO {
	out := []namedDTO{}
	for _, n := range list {
		out = append(out, namedDTO{ID: n.ID, Name: n.Name, LogoPath: optional(n.Logo), OriginCountry: n.Country})
	}
	return out
}

type personDTO struct {
	ID          int     `json:"id"`
	CreditID    string  `json:"creditId"`
	Name        string  `json:"name"`
	Character   string  `json:"character,omitempty"`
	Job         string  `json:"job,omitempty"`
	Department  string  `json:"department,omitempty"`
	Order       int     `json:"order"`
	Gender      int     `json:"gender"`
	ProfilePath *string `json:"profilePath"`
}

func peopleOf(list []tmdb.Person) []personDTO {
	out := []personDTO{}
	for _, p := range list {
		out = append(out, personDTO{
			ID: p.ID, CreditID: p.CreditID, Name: p.Name, Character: p.Character, Job: p.Job, Department: p.Department,
			Order: p.Order, Gender: p.Gender, ProfilePath: optional(p.Profile),
		})
	}
	return out
}

type creditsDTO struct {
	Cast []personDTO `json:"cast"`
	Crew []personDTO `json:"crew"`
}

type videoDTO struct {
	URL  string `json:"url"`
	Key  string `json:"key"`
	Name string `json:"name"`
	Site string `json:"site"`
	Type string `json:"type"`
	Size int    `json:"size"`
}

func videosOf(list []tmdb.Video) []videoDTO {
	out := []videoDTO{}
	for _, v := range list {
		if v.Site != "YouTube" {
			continue
		}
		out = append(out, videoDTO{
			URL: "https://www.youtube.com/watch?v=" + v.Key, Key: v.Key, Name: v.Name, Site: v.Site, Type: v.Type, Size: v.Size,
		})
	}
	return out
}

type externalDTO struct {
	IMDb string `json:"imdbId,omitempty"`
	TVDB int    `json:"tvdbId,omitempty"`
}

// detailsDTO is what Seerr's MovieDetails and TvDetails share.
type detailsDTO struct {
	resultDTO
	Tagline             string      `json:"tagline"`
	Status              string      `json:"status"`
	Homepage            string      `json:"homepage,omitempty"`
	Genres              []namedDTO  `json:"genres"`
	Credits             creditsDTO  `json:"credits"`
	ExternalIDs         externalDTO `json:"externalIds"`
	ProductionCompanies []namedDTO  `json:"productionCompanies"`
	RelatedVideos       []videoDTO  `json:"relatedVideos"`
	Keywords            []namedDTO  `json:"keywords"`
	WatchProviders      []struct{}  `json:"watchProviders"`
}

func detailsOf(d tmdb.Details, info *mediaDTO) detailsDTO {
	return detailsDTO{
		resultDTO: resultOf(d.Entry, info), Tagline: d.Tagline, Status: d.Status, Homepage: d.Homepage, Genres: namedOf(d.Genres),
		Credits:     creditsDTO{Cast: peopleOf(d.Credits.Cast), Crew: peopleOf(d.Credits.Crew)},
		ExternalIDs: externalDTO{IMDb: d.External.IMDb, TVDB: d.External.TVDB}, ProductionCompanies: namedOf(d.Companies),
		RelatedVideos: videosOf(d.Videos.Results), Keywords: []namedDTO{}, WatchProviders: []struct{}{},
	}
}

type movieDTO struct {
	detailsDTO
	IMDb    string `json:"imdbId,omitempty"`
	Runtime int    `json:"runtime"`
	Budget  int64  `json:"budget"`
	Revenue int64  `json:"revenue"`
}

func movieOf(d tmdb.Details, info *mediaDTO) movieDTO {
	return movieDTO{detailsDTO: detailsOf(d, info), IMDb: d.External.IMDb, Runtime: d.Runtime, Budget: d.Budget, Revenue: d.Revenue}
}

type seasonDTO struct {
	ID           int     `json:"id"`
	SeasonNumber int     `json:"seasonNumber"`
	EpisodeCount int     `json:"episodeCount"`
	Name         string  `json:"name"`
	Overview     string  `json:"overview"`
	AirDate      string  `json:"airDate,omitempty"`
	PosterPath   *string `json:"posterPath"`
}

type tvDTO struct {
	detailsDTO
	EpisodeRunTime   []int       `json:"episodeRunTime"`
	LastAirDate      string      `json:"lastAirDate,omitempty"`
	InProduction     bool        `json:"inProduction"`
	NumberOfSeasons  int         `json:"numberOfSeasons"`
	NumberOfEpisodes int         `json:"numberOfEpisodes"`
	Networks         []namedDTO  `json:"networks"`
	Seasons          []seasonDTO `json:"seasons"`
}

func tvOf(d tmdb.Details, info *mediaDTO) tvDTO {
	out := tvDTO{
		detailsDTO: detailsOf(d, info), EpisodeRunTime: numbers(d.Runtimes), LastAirDate: d.LastAirDate, InProduction: d.InProduction,
		NumberOfSeasons: d.SeasonCount, NumberOfEpisodes: d.EpisodeCount, Networks: namedOf(d.Networks), Seasons: []seasonDTO{},
	}
	for _, season := range d.Seasons {
		out.Seasons = append(out.Seasons, seasonDTO{
			ID: season.ID, SeasonNumber: season.Number, EpisodeCount: season.Episodes, Name: season.Name,
			Overview: season.Overview, AirDate: season.Date, PosterPath: optional(season.Poster),
		})
	}
	return out
}
