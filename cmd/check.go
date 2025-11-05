package cmd

import (
	"errors"
	"github.com/spf13/cobra"
	"gowatcher/internal/checker"
	"fmt"
	"sync"
)

var checkCmd =&cobra.Command{
	Use: "check",
	Short: "Vérifie l'accessibilité des URLs fournies",
	Long: "La commande check permet de vérifier l'accessibilité des URLs fournies en argument.",
	Run: func(cmd *cobra.Command, args []string){
		target := []string {
		"https://www.google.com",
		"https://www.notarealwebsite.abc",
		"https://github.com",
		"https://www.movie.database/film/details",
		"https://www.gaming.news/release/new-game",
		"https://www.health.clinic/appointment/online",
		"https://www.car.manufacturer/model/electric",
		"https://www.home.decor/ideas/living-room",
		"https://www.environmental.org/project/clean-water",
		"https://www.space.agency/mission/mars",
		"https://www.fashion.magazine/trend/summer",
		"https://www.tech.conference/schedule/day1",
		"https://www.food.blog/recipe/dessert",
		"https://www.online.course/programming/python",
		"https://www.travel.guide/city/paris",
		"https://www.music.label/artist/new-album",
		"https://www.sports.club/events/match",
		"https://www.photography.tips/technique/lighting",
		"https://www.diy.tools/review/drill",
		"https://www.pet.vet/service/vaccination",
		"https://www.gardening.store/seeds/flower",
		"https://www.finance.advice/retirement/planning",
		"https://www.history.podcast/episode/ww2",
		"https://www.language.exchange/partner/find",
		"https://www.book.review/author/classic",
		"https://www.movie.review/genre/comedy",
		"https://www.gaming.forum/topic/strategy",
 	}

	var wg sync.WaitGroup
	wg.Add(len(target))

	for _, url := range target {
		go func(u string){
			defer wg.Done()
			result := checker.CheckURL(u)
			if result.Err != nil {
				var unreachable *checker.UnreachableError
				if errors.As(result.Err, &unreachable){
					fmt.Printf("%s est inaccessible: %v\n", unreachable.URL, unreachable.Err)
				}else{
					fmt.Printf("KO %s : erreur -%v\n", result.Target, result.Err)
				}
			}else{
				fmt.Printf("OK %s -%s\n", result.Target, result.Status)
			}
		}(url)
	}

	wg.Wait()
	},
}

func init(){
	rootCmd.AddCommand(checkCmd)
}
