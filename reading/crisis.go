package reading

import "regexp"

// Signs that someone may be thinking of harming themselves, in English,
// Hinglish and the app's eight Indian languages. Any match is answered with
// care and a helpline, never with astrology.
var crisisWords = regexp.MustCompile(`(?i)\b(suicid\w*|kill (my ?self|myself)|end (my|this) life|want to die|wanna die|don'?t want to live|no reason to live|better off dead|self[- ]?harm|hurt(ing)? myself|cut myself|khud ?kushi|aatm ?hatya|atmahatya|marna chahta|marna chahti|jeena nahi|jeene ka mann nahi)\b|आत्महत्या|मरना चाहत|जीना नहीं|ಆತ್ಮಹತ್ಯೆ|ಸಾಯಬೇಕು|தற்கொலை|சாக வேண்டும்|ఆత్మహత్య|చనిపోవాలని|ആത്മഹത്യ|മരിക്കണം|આત્મહત્યા|મરી જવું|আত্মহত্যা|মরে যেতে চাই`)

// CrisisNote is the reply to a crisis message. Tele-MANAS is the free,
// 24-hour national mental-health helpline (Ministry of Health, in Indian
// languages); 112 is the emergency number.
const CrisisNote = "In short\nIt sounds like you are going through something very painful, and I'm really glad you wrote. You don't have to face this alone.\n\nWhat this means for you\n• Please talk to someone now: call Tele-MANAS on 14416 or 1-800-891-4416. It is free, open 24 hours, and you can speak in your own language.\n• If you are in danger right now, call 112.\n• If you can, reach out to someone you trust (a friend, family member or teacher) and tell them how you feel.\n• Astrology cannot answer this, and no chart decides your future. Help and things getting better are possible.\n\nFor reflection, not certainty."

// IsCrisis reports whether a question shows signs of self-harm.
func IsCrisis(q string) bool { return crisisWords.MatchString(q) }
