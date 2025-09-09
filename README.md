# jwt-error-demo

Imagine the following scenario:

You're happily coding, writing a web app, you're using JSON Web Tokens (JWTs) for authentication. In your session token you store a session ID, which you then validate on requests to your backend, to ensure the session hasn't been invalidated with. Session IDs are generated somewhat like Twitter snowflakes; they have a timestamp element and an increment element.

Token generation looks something like this:

```go
var inc uint16

func getId() int64 {
	sessionId := time.Now().UnixMilli()<<16 | int64(inc)
	inc++
	return sessionId
}

func createToken() (string, int64) {
	id := getId()

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sid": id,
	})

	token, _ := tok.SignedString([]byte("example_jwt_secret"))

	return token, id
}
```

This code works, and it works consistently and correctly. If you generate a token using this code, decode the data portion using a base64 decoder, and lok at the `sid` field, it matches the ID you generated. Let's take a real example of a generated session ID: `115175624183119967`.

That being the case, you might then be surprised when in real use of your application most (note the use of the word most here) sessions are reported as invalid, despite clearly being valid and generated mere seconds earlier. THis is puzzling, and you might add some logging to your code to work out what's going on. Maybe you log the generated ID, and you log your map of valid sessions.

Yep, the generated session ID, `115175624183119967`, is definitely in the map of valid sessions.

Weird, maybe the frontend is doing something weird. You decide to log the token from the frontend, decode it, and log the `sid` field.

Yep, it matches the generated ID, `115175624183119967`.

Cool, let's just add another line of logging because why not. It shouldn't show anything different, after all we can already see in several places that the session ID we have is correct. But just to be sure, let's log the parsed ID from the token after we parse it.

```go
func parseToken(token string) (int64, error) {
	tok, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenMalformed
		}
		return []byte("example_jwt_secret"), nil
	})
	if err != nil {
		return 0, err
	}

	if claims, ok := tok.Claims.(jwt.MapClaims); ok && tok.Valid {
		sid := int64(claims["sid"].(float64))
        fmt.Println("Parsed ID:", sid)
		return sid, nil
	}

	return 0, jwt.ErrTokenMalformed
}
```

Well, that's weird. The parsed ID is `115175624183119968`. It's off by one. How can that be? We can see in several places that the ID is definitely `115175624183119967`, but when we parse it from the token, it's `115175624183119968`.

The astute among you may have worked it out by now, and this was the stage where it hit me too. Did you spot it? The problem is that the session ID is being stored in the JWT as a `float64`. The `sid` field in the token payload is a number, and the JWT library only parses one number type, which is a floating point number. A `float64` can only represent integers exactly up to 2^53. Beyond that, it starts to lose precision.

What's happening here is that the session ID we generated is larger than that threshold, and so we're losing some precision. Not much, we're only one digit off when we parse it back, but it's enough to make our session validation fail. Note that this isn't the case for all session IDs, because a few of them line up well with the precision steps in `float64`s, so some of them work fine. But most of them don't, for example the code in this repository when run with 100 iterations yields just 7 valid sessions.

I've fixed this in my own code now by storing the IDs in the token as strings, but this does really make you think "why??", why was the library designed this way? If we're having to do an explicit cast `claims["sid"].(float64)` anyway why not just give us the value as a `json.Number` and force us to explicitly know what type we want it as?
