#!/usr/bin/env python3
"""Source for modules/d7_social/emotion_context/themes/everyday/theme.json
(Task 7.A Read the Emotion in Context).

Five emotions, two everyday situations each. Every situation has a context
sentence, a clear line and a subtle line (what the person says), and a tone of
voice for each. Neutral situations (for "not enough information") have a bland
context and line. Names are fictional. Culturally local, no sarcasm.

Run:  python3 tools/content/build_emotion_context.py
"""
import json, pathlib

E = {
 "happy": [
  {"who": ("Priya", "பிரியா", "प्रिया"),
   "ctx": ("Priya has just heard that she got the job she applied for.", "பிரியா விண்ணப்பித்த வேலை கிடைத்தது என்று இப்போதுதான் தெரிந்தது.", "प्रिया को अभी पता चला कि उसे वह नौकरी मिल गई जिसके लिए उसने आवेदन किया था।"),
   "clear": ("I can't believe it, this is wonderful!", "நம்பவே முடியவில்லை, அருமை!", "यक़ीन नहीं होता, यह तो कमाल है!"),
   "subtle": ("That's nice news.", "நல்ல செய்திதான்.", "अच्छी ख़बर है।"),
   "tone": ("her voice is bright and quick", "அவள் குரல் உற்சாகமாக, வேகமாக உள்ளது", "उसकी आवाज़ खिली हुई और तेज़ है"),
   "tone_subtle": ("her voice is warm", "அவள் குரல் இதமாக உள்ளது", "उसकी आवाज़ में गर्मजोशी है")},
  {"who": ("Mohan", "மோகன்", "मोहन"),
   "ctx": ("Mohan's old school friend has come to visit after many years.", "பல ஆண்டுகளுக்குப் பிறகு மோகனின் பள்ளி நண்பர் பார்க்க வந்திருக்கிறார்.", "कई सालों बाद मोहन का स्कूल का दोस्त मिलने आया है।"),
   "clear": ("Come in, come in! It's so good to see you!", "வா, வா! உன்னைப் பார்த்ததில் ரொம்ப சந்தோஷம்!", "आओ, आओ! तुम्हें देखकर बहुत ख़ुशी हुई!"),
   "subtle": ("Oh, it's you. Come in.", "ஓ, நீயா. உள்ளே வா.", "अरे, तुम हो। अंदर आओ।"),
   "tone": ("his voice is loud and cheerful", "அவன் குரல் சத்தமாக, மகிழ்ச்சியாக உள்ளது", "उसकी आवाज़ ऊँची और ख़ुशी भरी है"),
   "tone_subtle": ("his voice is pleased", "அவன் குரலில் திருப்தி தெரிகிறது", "उसकी आवाज़ में संतोष है")}],
 "sad": [
  {"who": ("Ravi", "ரவி", "रवि"),
   "ctx": ("Ravi's old dog died yesterday.", "ரவியின் வயதான நாய் நேற்று இறந்துவிட்டது.", "रवि का बूढ़ा कुत्ता कल मर गया।"),
   "clear": ("I keep looking for him at the door.", "வாசலில் அவனைத் தேடிக்கொண்டே இருக்கிறேன்.", "मैं बार-बार दरवाज़े पर उसे ढूँढता हूँ।"),
   "subtle": ("It's fine. I'll manage.", "பரவாயில்லை. சமாளித்துக்கொள்வேன்.", "ठीक है। सँभाल लूँगा।"),
   "tone": ("his voice is low and slow", "அவன் குரல் தாழ்ந்து, மெதுவாக உள்ளது", "उसकी आवाज़ धीमी और भारी है"),
   "tone_subtle": ("his voice is quiet", "அவன் குரல் அமைதியாக உள்ளது", "उसकी आवाज़ शांत है")},
  {"who": ("Lakshmi", "லட்சுமி", "लक्ष्मी"),
   "ctx": ("Lakshmi's closest friend has moved to another city.", "லட்சுமியின் நெருங்கிய தோழி வேறு ஊருக்குக் குடிபோய்விட்டாள்.", "लक्ष्मी की सबसे क़रीबी सहेली दूसरे शहर चली गई है।"),
   "clear": ("The evenings feel so empty now.", "இப்போது மாலை நேரங்கள் வெறுமையாக இருக்கின்றன.", "अब शामें बहुत सूनी लगती हैं।"),
   "subtle": ("I'll get used to it.", "பழகிக்கொள்வேன்.", "आदत पड़ जाएगी।"),
   "tone": ("her voice is soft and breaking", "அவள் குரல் மெலிதாக, தழுதழுக்கிறது", "उसकी आवाज़ धीमी है और भर्रा रही है"),
   "tone_subtle": ("her voice is flat", "அவள் குரலில் உற்சாகம் இல்லை", "उसकी आवाज़ में कोई उत्साह नहीं")}],
 "angry": [
  {"who": ("Meena", "மீனா", "मीना"),
   "ctx": ("A man pushes in front of Meena in the ration-shop queue.", "ரேஷன் கடை வரிசையில் ஒருவர் மீனாவுக்கு முன்னால் நுழைகிறார்.", "राशन की लाइन में एक आदमी मीना के आगे घुस जाता है।"),
   "clear": ("That's not fair! I was here first!", "இது நியாயம் இல்லை! நான்தான் முதலில் வந்தேன்!", "यह ठीक नहीं है! मैं पहले आई थी!"),
   "subtle": ("Okay. I'll wait, then.", "சரி. அப்போ நான் காத்திருக்கிறேன்.", "ठीक है। तो मैं इंतज़ार कर लेती हूँ।"),
   "tone": ("her voice is loud and sharp", "அவள் குரல் சத்தமாக, கூர்மையாக உள்ளது", "उसकी आवाज़ ऊँची और तीखी है"),
   "tone_subtle": ("her voice is tight", "அவள் குரல் இறுக்கமாக உள்ளது", "उसकी आवाज़ में खिंचाव है")},
  {"who": ("Suresh", "சுரேஷ்", "सुरेश"),
   "ctx": ("Suresh's neighbour played loud music until 2 in the night again.", "சுரேஷின் பக்கத்து வீட்டார் மீண்டும் இரவு 2 மணி வரை சத்தமாகப் பாட்டு போட்டார்.", "सुरेश के पड़ोसी ने फिर रात 2 बजे तक तेज़ गाना बजाया।"),
   "clear": ("This is the third time this week! Enough!", "இந்த வாரம் இது மூன்றாவது முறை! போதும்!", "इस हफ़्ते यह तीसरी बार है! बस बहुत हुआ!"),
   "subtle": ("Hm. Again last night.", "ம். நேற்றிரவும் அப்படித்தான்.", "हम्म। कल रात फिर से।"),
   "tone": ("his voice is raised", "அவன் குரல் உயர்ந்துள்ளது", "उसकी आवाज़ ऊँची हो गई है"),
   "tone_subtle": ("his voice is clipped", "அவன் சுருக்கமாக, வெடுக்கென்று பேசுகிறான்", "वह रूखेपन से छोटा जवाब देता है")}],
 "worried": [
  {"who": ("Arun", "அருண்", "अरुण"),
   "ctx": ("Arun is waiting for his exam results, which come out today.", "இன்று வெளியாகும் தேர்வு முடிவுகளுக்காக அருண் காத்திருக்கிறான்.", "अरुण अपनी परीक्षा के नतीजों का इंतज़ार कर रहा है, जो आज आएँगे।"),
   "clear": ("What if I didn't pass? What will I do?", "தேர்ச்சி பெறவில்லை என்றால்? என்ன செய்வேன்?", "अगर मैं पास नहीं हुआ तो? मैं क्या करूँगा?"),
   "subtle": ("I hope it's okay.", "சரியாக இருக்கும் என்று நம்புகிறேன்.", "उम्मीद है ठीक होगा।"),
   "tone": ("his voice is shaky and fast", "அவன் குரல் நடுங்கி, வேகமாக உள்ளது", "उसकी आवाज़ काँप रही है और तेज़ है"),
   "tone_subtle": ("his voice is a little unsteady", "அவன் குரல் சற்று நிலையில்லாமல் உள்ளது", "उसकी आवाज़ थोड़ी अस्थिर है")},
  {"who": ("Anjali", "அஞ்சலி", "अंजलि"),
   "ctx": ("It is late at night and Anjali's mother has not come home yet.", "இரவு நேரமாகிவிட்டது, அஞ்சலியின் அம்மா இன்னும் வீட்டுக்கு வரவில்லை.", "रात हो गई है और अंजलि की माँ अभी तक घर नहीं आई हैं।"),
   "clear": ("Why isn't she answering her phone? Something is wrong.", "அவள் ஏன் போனை எடுக்கவில்லை? ஏதோ சரியில்லை.", "वे फ़ोन क्यों नहीं उठा रहीं? कुछ गड़बड़ है।"),
   "subtle": ("She's usually back by now.", "வழக்கமாக இந்த நேரத்துக்கு வந்துவிடுவாள்.", "आमतौर पर वे अब तक आ जाती हैं।"),
   "tone": ("her voice is tense and high", "அவள் குரல் பதற்றமாக, உயர்ந்து உள்ளது", "उसकी आवाज़ घबराई हुई और ऊँची है"),
   "tone_subtle": ("her voice is a little tense", "அவள் குரலில் சற்றுப் பதற்றம்", "उसकी आवाज़ में थोड़ी घबराहट है")}],
 "surprised": [
  {"who": ("Kavya", "காவ்யா", "काव्या"),
   "ctx": ("Kavya opens the door and her friends shout 'Happy birthday!'", "காவ்யா கதவைத் திறந்ததும் நண்பர்கள் 'பிறந்தநாள் வாழ்த்துகள்!' என்று கத்துகிறார்கள்.", "काव्या दरवाज़ा खोलती है और दोस्त चिल्लाते हैं 'जन्मदिन मुबारक!'"),
   "clear": ("Oh! I had no idea! When did you plan this?", "ஓ! எனக்குத் தெரியவே இல்லை! எப்போது திட்டமிட்டீர்கள்?", "अरे! मुझे तो पता ही नहीं था! यह कब प्लान किया?"),
   "subtle": ("Oh. Really?", "ஓ. நிஜமாகவா?", "ओह। सच में?"),
   "tone": ("her voice jumps up suddenly", "அவள் குரல் திடீரென்று உயர்கிறது", "उसकी आवाज़ अचानक ऊँची हो जाती है"),
   "tone_subtle": ("her voice rises a little", "அவள் குரல் சற்று உயர்கிறது", "उसकी आवाज़ थोड़ी ऊपर जाती है")},
  {"who": ("Vijay", "விஜய்", "विजय"),
   "ctx": ("Vijay finds 500 rupees in an old shirt pocket.", "பழைய சட்டைப் பையில் விஜய்க்கு 500 ரூபாய் கிடைக்கிறது.", "विजय को पुरानी कमीज़ की जेब में 500 रुपये मिलते हैं।"),
   "clear": ("What? Where did this come from?", "என்ன? இது எங்கிருந்து வந்தது?", "क्या? यह कहाँ से आया?"),
   "subtle": ("Huh. Look at that.", "அட. இதைப் பார்.", "अरे। यह देखो।"),
   "tone": ("his voice is high and sudden", "அவன் குரல் திடீரென்று உயர்ந்து ஒலிக்கிறது", "उसकी आवाज़ अचानक ऊँची हो जाती है"),
   "tone_subtle": ("his voice lifts a little", "அவன் குரல் சற்று உயர்கிறது", "उसकी आवाज़ थोड़ी उठती है")}],
}
NEUTRAL = [
 {"who": ("Divya", "திவ்யா", "दिव्या"), "ctx": ("Divya is sitting at the bus stop.", "திவ்யா பேருந்து நிறுத்தத்தில் உட்கார்ந்திருக்கிறாள்.", "दिव्या बस स्टॉप पर बैठी है।"),
  "line": ("Okay.", "சரி.", "ठीक है।"), "tone": ("her voice is even", "அவள் குரல் சாதாரணமாக உள்ளது", "उसकी आवाज़ सामान्य है")},
 {"who": ("Karthik", "கார்த்திக்", "कार्तिक"), "ctx": ("Karthik is reading a message on his phone.", "கார்த்திக் போனில் ஒரு செய்தியைப் படிக்கிறான்.", "कार्तिक फ़ोन पर एक संदेश पढ़ रहा है।"),
  "line": ("Hmm.", "ம்.", "हम्म।"), "tone": ("his voice gives nothing away", "அவன் குரலில் எதுவும் தெரியவில்லை", "उसकी आवाज़ से कुछ पता नहीं चलता")},
 {"who": ("Selvi", "செல்வி", "सेल्वी"), "ctx": ("Selvi has just put down the phone.", "செல்வி இப்போதுதான் போனை வைத்தாள்.", "सेल्वी ने अभी फ़ोन रखा है।"),
  "line": ("That was my sister.", "அது என் அக்கா.", "वह मेरी बहन थी।"), "tone": ("her voice is plain", "அவள் குரல் சாதாரணமாக உள்ளது", "उसकी आवाज़ साधारण है")},
 {"who": ("Joseph", "ஜோசப்", "जोसेफ़"), "ctx": ("Joseph is standing outside the office.", "ஜோசப் அலுவலகத்துக்கு வெளியே நிற்கிறார்.", "जोसेफ़ दफ़्तर के बाहर खड़े हैं।"),
  "line": ("They called my name.", "என் பெயரைக் கூப்பிட்டார்கள்.", "उन्होंने मेरा नाम पुकारा।"), "tone": ("his voice is steady", "அவர் குரல் நிதானமாக உள்ளது", "उनकी आवाज़ स्थिर है")},
]
NAMES = {"happy": ("Happy", "மகிழ்ச்சி", "ख़ुश"), "sad": ("Sad", "சோகம்", "उदास"), "angry": ("Angry", "கோபம்", "ग़ुस्सा"),
         "worried": ("Worried", "கவலை", "चिंतित"), "surprised": ("Surprised", "ஆச்சரியம்", "हैरान")}


def L(t):
    return {"en": t[0], "ta": t[1], "hi": t[2]}


out = {"name": {"en": "Everyday moments", "ta": "அன்றாடத் தருணங்கள்", "hi": "रोज़मर्रा के पल"},
       "emotions": {k: L(v) for k, v in NAMES.items()},
       "situations": {e: [{k: L(v) for k, v in s.items()} for s in lst] for e, lst in E.items()},
       "neutral": [{k: L(v) for k, v in s.items()} for s in NEUTRAL]}
p = pathlib.Path(__file__).resolve().parents[2] / "modules/d7_social/emotion_context/themes/everyday/theme.json"
p.write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
print("wrote", p)
