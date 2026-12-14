package jeopardy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func generateXML(rounds int, themesPerRound int, questionsPerTheme int) string {
	var b strings.Builder
	b.WriteString(`<package><rounds>`)
	for r := range rounds {
		b.WriteString(`<round>`)
		b.WriteString(`<themes>`)
		for t := range themesPerRound {
			name := fmt.Sprintf("theme_%d_%d", r+1, t+1)
			b.WriteString(fmt.Sprintf(`<theme name="%s"><questions>`, name))
			for q := range questionsPerTheme {
				price := (q + 1) * 100 * (r + 1)
				b.WriteString(fmt.Sprintf(`<question price="%d">`, price))
				b.WriteString(fmt.Sprintf(`<scenario><atom>Question %d-%d-%d</atom><atom type="marker"></atom><atom>Post text</atom></scenario>`, r+1, t+1, q+1))
				b.WriteString(fmt.Sprintf(`<right><answer>Answer %d-%d-%d</answer></right>`, r+1, t+1, q+1))
				b.WriteString(`</question>`)
			}
			b.WriteString(`</questions></theme>`)
		}
		b.WriteString(`</themes>`)
		b.WriteString(`</round>`)
	}
	b.WriteString(`</rounds></package>`)
	return b.String()
}

func generateXMLWithFinal(rounds int, themesPerRound int, questionsPerTheme int, finalThemes int) string {
	var b strings.Builder
	b.WriteString(`<package><rounds>`)
	for r := range rounds {
		b.WriteString(`<round>`)
		b.WriteString(`<themes>`)
		for t := range themesPerRound {
			name := fmt.Sprintf("theme_%d_%d", r+1, t+1)
			b.WriteString(fmt.Sprintf(`<theme name="%s"><questions>`, name))
			for q := range questionsPerTheme {
				price := (q + 1) * 100 * (r + 1)
				b.WriteString(fmt.Sprintf(`<question price="%d">`, price))
				b.WriteString(fmt.Sprintf(`<scenario><atom>Question %d-%d-%d</atom></scenario>`, r+1, t+1, q+1))
				b.WriteString(fmt.Sprintf(`<right><answer>Answer %d-%d-%d</answer></right>`, r+1, t+1, q+1))
				b.WriteString(`</question>`)
			}
			b.WriteString(`</questions></theme>`)
		}
		b.WriteString(`</themes>`)
		b.WriteString(`</round>`)
	}
	b.WriteString(`<round><themes>`)
	for t := range finalThemes {
		name := fmt.Sprintf("final_%d", t+1)
		b.WriteString(fmt.Sprintf(`<theme name="%s"><questions>`, name))
		b.WriteString(fmt.Sprintf(`<question price="0"><scenario><atom>Final Q %d</atom></scenario><right><answer>Final A %d</answer></right></question>`, t+1, t+1))
		b.WriteString(`</questions></theme>`)
	}
	b.WriteString(`</themes></round>`)
	b.WriteString(`</rounds></package>`)
	return b.String()
}

func questionKey(themeName string, value int) string {
	return fmt.Sprintf("%s:%d", themeName, value)
}

func TestGame(test *testing.T) {
	test.Parallel()

	game := NewGame()
	if game.GetToken() == "" {
		test.Fatalf("game token is '%s'", game.GetToken())
	}

	err := game.Parse(strings.NewReader(generateXML(2, 3, 4)))
	assert.Nil(test, err)
	assert.Equal(test, 2, len(game.Rounds))
	assert.False(test, game.Rounds[0].IsFinal)
	assert.False(test, game.Rounds[1].IsFinal)
	assert.Equal(test, "waiting_for_players", game.State.Value)

	err = game.RegisterPlayer("PLAYER1")
	assert.Nil(test, err)
	err = game.RegisterPlayer("PLAYER2")
	assert.Nil(test, err)
	err = game.RegisterPlayer("PLAYER3")
	assert.Nil(test, err)
	assert.Equal(test, 3, len(game.Players))

	err = game.RegisterPlayer("PLAYER1")
	assert.Nil(test, err)
	assert.Equal(test, 3, len(game.Players))

	_, err = game.ProcessCommand("next", map[string]any{"from": "waiting_for_players"})
	assert.Nil(test, err)
	assert.Equal(test, "intro", game.State.Value)

	_, err = game.ProcessCommand("next", map[string]any{"from": "intro"})
	assert.Nil(test, err)
	assert.Equal(test, "themes_all", game.State.Value)

	_, err = game.ProcessCommand("next", map[string]any{"from": "themes_all"})
	assert.Nil(test, err)
	assert.Equal(test, "round", game.State.Value)

	_, err = game.ProcessCommand("next", map[string]any{"from": "round"})
	assert.Nil(test, err)
	assert.Equal(test, "round_themes", game.State.Value)

	_, err = game.ProcessCommand("next", map[string]any{"from": "round_themes"})
	assert.Nil(test, err)
	assert.Equal(test, "questions", game.State.Value)

	_, err = game.ProcessCommand("next", map[string]any{"from": "questions"})
	assert.EqualError(test, err, "nothing to do")

	_, err = game.ProcessCommand("chooseQuestion", map[string]any{"question": questionKey("theme_1_1", 100)})
	assert.Nil(test, err)
	assert.Equal(test, "question", game.State.Value)
	assert.NotNil(test, game.State.Question)

	_, err = game.ProcessCommand("next", map[string]any{"from": "question"})
	assert.Nil(test, err)
	assert.Equal(test, "answer", game.State.Value)

	_, err = game.ProcessCommand("buttonClick", map[string]any{"player": "PLAYER1"})
	assert.Nil(test, err)
	assert.Equal(test, game.Players[0], game.State.Answerer)

	_, err = game.ProcessCommand("answer", map[string]any{"correct": true})
	assert.Nil(test, err)
	assert.Equal(test, 100, game.Players[0].Balance)
	assert.Nil(test, game.State.Answerer)
	assert.Equal(test, "question_end", game.State.Value)

	_, err = game.ProcessCommand("next", map[string]any{"from": "question_end"})
	assert.Nil(test, err)
	assert.Equal(test, "questions", game.State.Value)
	assert.Nil(test, game.State.Question)

	_, err = game.ProcessCommand("chooseQuestion", map[string]any{"question": questionKey("theme_1_1", 200)})
	assert.Nil(test, err)
	assert.Equal(test, "question", game.State.Value)

	_, err = game.ProcessCommand("next", map[string]any{"from": "question"})
	assert.Nil(test, err)

	_, err = game.ProcessCommand("buttonClick", map[string]any{"player": "PLAYER2"})
	assert.Nil(test, err)

	_, err = game.ProcessCommand("answer", map[string]any{"correct": false})
	assert.Nil(test, err)
	assert.Equal(test, -200, game.Players[1].Balance)
	assert.Nil(test, game.State.Answerer)

	_, err = game.ProcessCommand("buttonClick", map[string]any{"player": "PLAYER3"})
	assert.Nil(test, err)

	_, err = game.ProcessCommand("answer", map[string]any{"correct": true})
	assert.Nil(test, err)
	assert.Equal(test, 200, game.Players[2].Balance)

	_, err = game.ProcessCommand("skipQuestion", map[string]any{})
	assert.EqualError(test, err, "nothing to do")

	for _, theme := range game.Round.Themes {
		for _, q := range theme.Questions {
			if q.IsProcessed {
				continue
			}
			key := questionKey(theme.Name, q.Value)
			_, err = game.ProcessCommand("chooseQuestion", map[string]any{"question": key})
			assert.Nil(test, err)

			_, err = game.ProcessCommand("skipQuestion", map[string]any{})
			assert.Nil(test, err)

			if game.State.Value == "question_end" {
				_, err = game.ProcessCommand("next", map[string]any{"from": "question_end"})
				assert.Nil(test, err)
			}
		}
	}

	assert.Equal(test, "round", game.State.Value)
	assert.Equal(test, 2, game.Round.Number)

	_, err = game.ProcessCommand("setBalance", map[string]any{"balanceList": []any{100.0, 200.0, 300.0}})
	assert.Nil(test, err)
	assert.Equal(test, 100, game.Players[0].Balance)
	assert.Equal(test, 200, game.Players[1].Balance)
	assert.Equal(test, 300, game.Players[2].Balance)

	_, err = game.ProcessCommand("setRound", map[string]any{"round": 1.0})
	assert.Nil(test, err)
	assert.Equal(test, "round", game.State.Value)
	assert.Equal(test, 1, game.Round.Number)

	_, err = game.ProcessCommand("unknown_method", map[string]any{})
	assert.EqualError(test, err, "unknown method")
}

func TestGameWithFinal(test *testing.T) {
	test.Parallel()

	game := NewGame()

	err := game.Parse(strings.NewReader(generateXMLWithFinal(1, 2, 1, 3)))
	assert.Nil(test, err)
	assert.Equal(test, 2, len(game.Rounds))
	assert.True(test, game.Rounds[1].IsFinal)

	err = game.RegisterPlayer("PLAYER1")
	assert.Nil(test, err)
	err = game.RegisterPlayer("PLAYER2")
	assert.Nil(test, err)

	_, err = game.ProcessCommand("next", map[string]any{"from": "waiting_for_players"})
	assert.Nil(test, err)
	_, err = game.ProcessCommand("next", map[string]any{"from": "intro"})
	assert.Nil(test, err)
	_, err = game.ProcessCommand("next", map[string]any{"from": "themes_all"})
	assert.Nil(test, err)
	_, err = game.ProcessCommand("next", map[string]any{"from": "round"})
	assert.Nil(test, err)
	_, err = game.ProcessCommand("next", map[string]any{"from": "round_themes"})
	assert.Nil(test, err)

	for _, theme := range game.Round.Themes {
		for _, q := range theme.Questions {
			if q.IsProcessed {
				continue
			}
			key := questionKey(theme.Name, q.Value)
			_, err = game.ProcessCommand("chooseQuestion", map[string]any{"question": key})
			assert.Nil(test, err)

			_, err = game.ProcessCommand("next", map[string]any{"from": "question"})
			assert.Nil(test, err)

			_, err = game.ProcessCommand("buttonClick", map[string]any{"player": "PLAYER1"})
			assert.Nil(test, err)

			_, err = game.ProcessCommand("answer", map[string]any{"correct": true})
			assert.Nil(test, err)

			if game.State.Value == "question_end" {
				_, err = game.ProcessCommand("next", map[string]any{"from": "question_end"})
				assert.Nil(test, err)
			}
		}
	}

	assert.Equal(test, "round", game.State.Value)
	assert.Equal(test, 2, game.Round.Number)
	assert.True(test, game.Round.IsFinal)

	_, err = game.ProcessCommand("next", map[string]any{"from": "round"})
	assert.Nil(test, err)
	assert.Equal(test, "final_themes", game.State.Value)

	themes := game.Round.Themes
	_, err = game.ProcessCommand("removeFinalTheme", map[string]any{"theme": themes[0].Name})
	assert.Nil(test, err)
	assert.Equal(test, "final_themes", game.State.Value)

	_, err = game.ProcessCommand("removeFinalTheme", map[string]any{"theme": themes[1].Name})
	assert.Nil(test, err)
	assert.Equal(test, "final_bets", game.State.Value)
	assert.NotNil(test, game.State.Question)

	game.Players[0].Balance = 500
	game.Players[1].Balance = 300

	_, err = game.ProcessCommand("finalBet", map[string]any{"player": "PLAYER1", "bet": 200.0})
	assert.Nil(test, err)
	assert.Equal(test, 200, game.Players[0].FinalBet)

	_, err = game.ProcessCommand("finalBet", map[string]any{"player": "PLAYER2", "bet": 150.0})
	assert.Nil(test, err)
	assert.Equal(test, 150, game.Players[1].FinalBet)

	_, err = game.ProcessCommand("next", map[string]any{"from": "final_bets"})
	assert.Nil(test, err)
	assert.Equal(test, "final_question", game.State.Value)

	_, err = game.ProcessCommand("next", map[string]any{"from": "final_question"})
	assert.Nil(test, err)
	assert.Equal(test, "final_answer", game.State.Value)

	_, err = game.ProcessCommand("finalAnswer", map[string]any{"player": "PLAYER1", "answer": "my answer"})
	assert.Nil(test, err)
	assert.Equal(test, "my answer", game.Players[0].FinalAnswer)

	_, err = game.ProcessCommand("finalAnswer", map[string]any{"player": "PLAYER2", "answer": "other answer"})
	assert.Nil(test, err)

	_, err = game.ProcessCommand("next", map[string]any{"from": "final_answer"})
	assert.Nil(test, err)
	assert.Equal(test, "final_player_answer", game.State.Value)
	assert.NotNil(test, game.State.Answerer)

	_, err = game.ProcessCommand("finalPlayerAnswer", map[string]any{"correct": true})
	assert.Nil(test, err)
	assert.Equal(test, "final_player_bet", game.State.Value)

	_, err = game.ProcessCommand("next", map[string]any{"from": "final_player_bet"})
	assert.Nil(test, err)

	if game.State.Value == "final_player_answer" {
		_, err = game.ProcessCommand("finalPlayerAnswer", map[string]any{"correct": false})
		assert.Nil(test, err)
		_, err = game.ProcessCommand("next", map[string]any{"from": "final_player_bet"})
		assert.Nil(test, err)
	}

	assert.Equal(test, "game_end", game.State.Value)
}

func TestAuctionAndBagcat(test *testing.T) {
	test.Parallel()

	xml := `<package><rounds><round><themes>
		<theme name="T1"><questions>
			<question price="100"><type name="auction"></type>
				<scenario><atom>Auction Q</atom></scenario>
				<right><answer>Auction A</answer></right>
			</question>
			<question price="200"><type name="bagcat"><param name="theme">Secret Theme</param></type>
				<scenario><atom>Bagcat Q</atom></scenario>
				<right><answer>Bagcat A</answer></right>
			</question>
			<question price="300">
				<scenario><atom>Standard Q</atom></scenario>
				<right><answer>Standard A</answer></right>
			</question>
		</questions></theme>
	</themes></round></rounds></package>`

	game := NewGame()
	err := game.Parse(strings.NewReader(xml))
	assert.Nil(test, err)

	err = game.RegisterPlayer("P1")
	assert.Nil(test, err)
	err = game.RegisterPlayer("P2")
	assert.Nil(test, err)

	_, err = game.ProcessCommand("next", map[string]any{"from": "waiting_for_players"})
	assert.Nil(test, err)
	_, err = game.ProcessCommand("next", map[string]any{"from": "intro"})
	assert.Nil(test, err)
	_, err = game.ProcessCommand("next", map[string]any{"from": "themes_all"})
	assert.Nil(test, err)
	_, err = game.ProcessCommand("next", map[string]any{"from": "round"})
	assert.Nil(test, err)
	_, err = game.ProcessCommand("next", map[string]any{"from": "round_themes"})
	assert.Nil(test, err)

	_, err = game.ProcessCommand("chooseQuestion", map[string]any{"question": questionKey("T1", 100)})
	assert.Nil(test, err)
	assert.Equal(test, "question_event", game.State.Value)
	assert.Equal(test, "auction", game.State.Question.Type)

	_, err = game.ProcessCommand("setAnswererAndBet", map[string]any{"player": "P1", "bet": 500.0})
	assert.Nil(test, err)
	assert.Equal(test, "question", game.State.Value)
	assert.Equal(test, game.Players[0], game.State.Answerer)

	_, err = game.ProcessCommand("next", map[string]any{"from": "question"})
	assert.Nil(test, err)
	assert.Equal(test, "answer", game.State.Value)

	_, err = game.ProcessCommand("answer", map[string]any{"correct": true})
	assert.Nil(test, err)
	assert.Equal(test, 500, game.Players[0].Balance)

	if game.State.Value == "question_end" {
		_, err = game.ProcessCommand("next", map[string]any{"from": "question_end"})
		assert.Nil(test, err)
	}

	_, err = game.ProcessCommand("chooseQuestion", map[string]any{"question": questionKey("T1", 200)})
	assert.Nil(test, err)
	assert.Equal(test, "question_event", game.State.Value)
	assert.Equal(test, "bagcat", game.State.Question.Type)

	_, err = game.ProcessCommand("setAnswererAndBet", map[string]any{"player": "P2", "bet": 300.0})
	assert.Nil(test, err)

	_, err = game.ProcessCommand("next", map[string]any{"from": "question"})
	assert.Nil(test, err)

	_, err = game.ProcessCommand("answer", map[string]any{"correct": false})
	assert.Nil(test, err)
	assert.Equal(test, -300, game.Players[1].Balance)
}

func TestParseSIQv5(test *testing.T) {
	test.Parallel()

	xml := `<package xmlns="https://github.com/VladimirKhil/SI/blob/master/assets/siq_5.xsd"><rounds><round><themes>
		<theme name="T1"><questions>
			<question price="100">
				<params>
					<param name="question" type="content"><item>Q text</item><item type="image" isRef="True">q.jpg</item></param>
					<param name="answer" type="content"><item type="image" isRef="True">a.jpg</item><item type="audio" isRef="True">a.mp3</item></param>
				</params>
				<right><answer>A1</answer><answer>A2</answer></right>
			</question>
			<question price="200" type="secretPublicPrice">
				<params>
					<param name="theme">Hidden theme</param>
					<param name="price" type="numberSet"><numberSet minimum="0" maximum="0" step="0" /></param>
					<param name="selectionMode">exceptCurrent</param>
					<param name="question" type="content"><item>Theme-first Q</item></param>
					<param name="answerType">select</param>
					<param name="answerOptions" type="group">
						<param name="A" type="content"><item>Opt A</item></param>
						<param name="B" type="content"><item type="image" isRef="True">b.jpg</item></param>
					</param>
				</params>
				<right><answer>B</answer></right>
			</question>
			<question price="300" type="stake">
				<params><param name="question" type="content"><item>Stake Q</item></param></params>
				<right><answer>S</answer></right>
			</question>
			<question price="400" type="secret">
				<params>
					<param name="question" type="content"><item>Secret Q</item></param>
					<param name="theme" />
				</params>
				<right><answer>X</answer></right>
			</question>
			<question price="500">
				<params>
					<param name="question" type="content"><item>Point Q</item></param>
					<param name="answerType">point</param>
					<param name="answerDeviation">0.17</param>
				</params>
				<right><answer>0.54,0.18</answer></right>
			</question>
		</questions></theme>
	</themes></round></rounds></package>`

	game := NewGame()
	err := game.Parse(strings.NewReader(xml))
	assert.Nil(test, err)

	questions := game.Rounds[0].Themes[0].Questions

	answerMedia := questions[0]
	assert.Equal(test, "Q text", *answerMedia.Text)
	assert.Equal(test, "Images/q.jpg", *answerMedia.Image)
	assert.Equal(test, "Images/a.jpg", *answerMedia.AnswerImage)
	assert.Equal(test, "Audio/a.mp3", *answerMedia.AnswerAudio)
	assert.Equal(test, "A1   A2", answerMedia.Answer)
	assert.Equal(test, "standard", answerMedia.Type)
	assert.Nil(test, answerMedia.AnswerOptions)
	assert.True(test, answerMedia.HasAnswerContent())

	themeFirst := questions[1]
	assert.Equal(test, "Theme-first Q", *themeFirst.Text)
	assert.Equal(test, "Hidden theme", *themeFirst.CustomTheme)
	assert.Equal(test, "bagcat", themeFirst.Type)
	assert.Equal(test, 2, len(themeFirst.AnswerOptions))
	assert.Equal(test, "A", themeFirst.AnswerOptions[0].Label)
	assert.Equal(test, "Opt A", *themeFirst.AnswerOptions[0].Text)
	assert.False(test, themeFirst.AnswerOptions[0].IsCorrect)
	assert.Equal(test, "Images/b.jpg", *themeFirst.AnswerOptions[1].Image)
	assert.True(test, themeFirst.AnswerOptions[1].IsCorrect)
	assert.True(test, themeFirst.HasAnswerContent())

	stake := questions[2]
	assert.Equal(test, "auction", stake.Type)
	assert.False(test, stake.HasAnswerContent())

	secret := questions[3]
	assert.Equal(test, "bagcat", secret.Type)
	assert.Equal(test, "T1", *secret.CustomTheme)

	point := questions[4]
	assert.Equal(test, "0.54,0.18 (±0.17)", point.Answer)
}

func TestParseEmptyRounds(test *testing.T) {
	test.Parallel()

	game := NewGame()
	err := game.Parse(strings.NewReader(`<package><rounds></rounds></package>`))
	assert.NotNil(test, err)
}
