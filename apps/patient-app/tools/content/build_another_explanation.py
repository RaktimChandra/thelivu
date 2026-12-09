#!/usr/bin/env python3
"""Source for modules/d7_social/another_explanation/themes/everyday/theme.json
(Task 7.C Consider Another Explanation).

Six emotionally safe, fictional situations (client design boundary). Each has:
  facts         what was actually seen or heard
  explanations  possible reasons; `fits` False means a stated fact rules it out.
                Unwelcome explanations ("he is upset with me") are kept as possible:
                the task trains considering alternatives and using evidence, not
                agreeing with a predetermined benign answer, and legitimate concerns
                are never framed as errors.
  statements    sentences to sort into "seen or heard" vs "a guess"
  news          new information, the explanation ids that fit after it, and the ids
                it clearly rules out
  find_out      ways to learn more; `useful` marks the ones that would actually help

Run:  python3 tools/content/build_another_explanation.py
"""
import json, pathlib

def T(en, ta, hi):
    return (en, ta, hi)

S = [
 {"id": "wave",
  "text": T("You wave to your neighbour Arun across the road. He does not wave back.", "சாலையின் மறுபக்கம் உள்ள பக்கத்து வீட்டு அருணைப் பார்த்துக் கை அசைக்கிறீர்கள். அவர் திரும்பக் கை அசைக்கவில்லை.", "आप सड़क के उस पार पड़ोसी अरुण को हाथ हिलाते हैं। वे जवाब में हाथ नहीं हिलाते।"),
  "facts": [T("Arun was walking fast and looking at his phone.", "அருண் வேகமாக நடந்துகொண்டிருந்தார், போனைப் பார்த்துக்கொண்டிருந்தார்.", "अरुण तेज़ चल रहे थे और फ़ोन देख रहे थे।"),
            T("It was a busy road with lots of traffic noise.", "அது நிறைய வாகனச் சத்தம் உள்ள பரபரப்பான சாலை.", "वह शोर-शराबे वाली व्यस्त सड़क थी।")],
  "expl": [("not_seen", True, T("He did not see me", "அவர் என்னைப் பார்க்கவில்லை", "उन्होंने मुझे देखा नहीं")),
           ("busy", True, T("He was in a hurry and busy with his phone", "அவசரத்தில், போனில் கவனமாக இருந்தார்", "वे जल्दी में थे और फ़ोन में लगे थे")),
           ("upset", True, T("He is upset with me about something", "ஏதோ காரணத்தால் என் மேல் வருத்தம்", "वे किसी बात पर मुझसे नाराज़ हैं")),
           ("worried", True, T("He had bad news on the phone", "போனில் அவருக்குக் கெட்ட செய்தி வந்தது", "उन्हें फ़ोन पर कोई बुरी ख़बर मिली")),
           ("glasses", True, T("He was not wearing his glasses", "அவர் கண்ணாடி அணியவில்லை", "उन्होंने चश्मा नहीं पहना था")),
           ("asleep", False, T("He was sitting at home asleep", "அவர் வீட்டில் தூங்கிக்கொண்டிருந்தார்", "वे घर पर सो रहे थे"))],
  "statements": [(T("Arun did not wave back.", "அருண் திரும்பக் கை அசைக்கவில்லை.", "अरुण ने जवाब में हाथ नहीं हिलाया।"), True),
                 (T("Arun was looking at his phone.", "அருண் போனைப் பார்த்துக்கொண்டிருந்தார்.", "अरुण फ़ोन देख रहे थे।"), True),
                 (T("Arun does not like me any more.", "அருணுக்கு இனி என்னைப் பிடிக்காது.", "अरुण अब मुझे पसंद नहीं करते।"), False),
                 (T("Arun ignored me on purpose.", "அருண் வேண்டுமென்றே என்னைப் புறக்கணித்தார்.", "अरुण ने जान-बूझकर मुझे अनदेखा किया।"), False)],
  "news": (T("Later, Arun knocks on your door: 'Sorry, I just saw your message. I was rushing to the hospital for my mother.'", "பிறகு அருண் உங்கள் கதவைத் தட்டுகிறார்: 'மன்னிக்கவும், இப்போதுதான் உங்கள் செய்தியைப் பார்த்தேன். அம்மாவுக்காக மருத்துவமனைக்கு அவசரமாகப் போய்க்கொண்டிருந்தேன்.'", "बाद में अरुण आपका दरवाज़ा खटखटाते हैं: 'माफ़ कीजिए, अभी आपका संदेश देखा। मैं माँ के लिए जल्दी-जल्दी अस्पताल जा रहा था।'"), ["not_seen", "busy", "worried"], ["upset"]),
  "find_out": [(T("Say hello next time you meet and see how he responds", "அடுத்த முறை சந்திக்கும்போது வணக்கம் சொல்லி, அவர் எப்படிப் பதில் சொல்கிறார் என்று பார்ப்பது", "अगली बार मिलने पर नमस्ते कहें और देखें वे कैसे जवाब देते हैं"), True),
               (T("Ask him kindly if everything is all right", "எல்லாம் சரியா என்று அன்பாகக் கேட்பது", "प्यार से पूछें कि सब ठीक है या नहीं"), True),
               (T("Keep thinking about it alone all night", "இரவு முழுவதும் தனியாக அதைப் பற்றியே யோசிப்பது", "पूरी रात अकेले इसी के बारे में सोचते रहें"), False)]},
 {"id": "reply",
  "text": T("You send your cousin Divya a long message about your week. She replies only: 'OK.'", "உங்கள் வாரத்தைப் பற்றி உறவினர் திவ்யாவுக்கு நீண்ட செய்தி அனுப்புகிறீர்கள். அவள் 'சரி.' என்று மட்டும் பதில் அனுப்புகிறாள்.", "आप अपनी रिश्तेदार दिव्या को अपने हफ़्ते के बारे में लंबा संदेश भेजते हैं। वह सिर्फ़ 'ठीक है।' लिखती है।"),
  "facts": [T("Divya replied within a minute.", "திவ்யா ஒரு நிமிடத்துக்குள் பதில் அனுப்பினாள்.", "दिव्या ने एक मिनट के अंदर जवाब दिया।"),
            T("It was a weekday afternoon, during her working hours.", "அது வார நாள் மதியம், அவளுடைய வேலை நேரம்.", "वह हफ़्ते के दिन की दोपहर थी, उसके काम का समय।")],
  "expl": [("at_work", True, T("She was at work and could not write much", "வேலையில் இருந்ததால் அதிகம் எழுத முடியவில்லை", "वह काम पर थी और ज़्यादा नहीं लिख सकी")),
           ("later", True, T("She plans to reply properly later", "பிறகு முழுமையாகப் பதில் எழுத நினைக்கிறாள்", "वह बाद में ठीक से जवाब देगी")),
           ("short_style", True, T("She always writes short messages", "அவள் எப்போதும் சுருக்கமாகவே எழுதுவாள்", "वह हमेशा छोटे संदेश लिखती है")),
           ("annoyed", True, T("She is annoyed with me", "என் மேல் எரிச்சலாக இருக்கிறாள்", "वह मुझसे चिढ़ी हुई है")),
           ("tired", True, T("She is tired today", "இன்று அவள் களைப்பாக இருக்கிறாள்", "वह आज थकी हुई है")),
           ("not_read", False, T("She has not seen my message at all", "என் செய்தியை அவள் பார்க்கவே இல்லை", "उसने मेरा संदेश देखा ही नहीं"))],
  "statements": [(T("Divya wrote 'OK.'", "திவ்யா 'சரி.' என்று எழுதினாள்.", "दिव्या ने 'ठीक है।' लिखा।"), True),
                 (T("She replied during working hours.", "வேலை நேரத்தில் பதில் அனுப்பினாள்.", "उसने काम के समय जवाब दिया।"), True),
                 (T("She does not care about my week.", "என் வாரத்தைப் பற்றி அவளுக்கு அக்கறை இல்லை.", "उसे मेरे हफ़्ते की परवाह नहीं।"), False),
                 (T("She is angry with me.", "அவள் என் மேல் கோபமாக இருக்கிறாள்.", "वह मुझसे नाराज़ है।"), False)],
  "news": (T("That evening Divya calls: 'Sorry for the short reply, I was in a meeting! Tell me everything.'", "அன்று மாலை திவ்யா அழைக்கிறாள்: 'சுருக்கமான பதிலுக்கு மன்னிக்கவும், கூட்டத்தில் இருந்தேன்! எல்லாவற்றையும் சொல்.'", "उस शाम दिव्या फ़ोन करती है: 'छोटे जवाब के लिए माफ़ करना, मैं मीटिंग में थी! सब बताओ।'"), ["at_work", "later"], ["annoyed"]),
  "find_out": [(T("Wait and see if she writes more later", "பிறகு அதிகம் எழுதுகிறாளா என்று காத்திருந்து பார்ப்பது", "इंतज़ार करें कि वह बाद में और लिखती है या नहीं"), True),
               (T("Call her in the evening when she is free", "அவள் ஓய்வாக இருக்கும் மாலையில் அழைப்பது", "शाम को जब वह ख़ाली हो, फ़ोन करें"), True),
               (T("Send ten more messages asking why", "ஏன் என்று கேட்டுப் பத்துச் செய்திகள் அனுப்புவது", "क्यों पूछते हुए दस और संदेश भेजें"), False)]},
 {"id": "laugh",
  "text": T("You walk into the tea shop and two people at a table laugh.", "நீங்கள் டீக்கடைக்குள் நுழைகிறீர்கள், ஒரு மேசையில் இருவர் சிரிக்கிறார்கள்.", "आप चाय की दुकान में जाते हैं और एक मेज़ पर बैठे दो लोग हँसते हैं।"),
  "facts": [T("They were looking at a phone together.", "இருவரும் சேர்ந்து ஒரு போனைப் பார்த்துக்கொண்டிருந்தார்கள்.", "दोनों साथ में एक फ़ोन देख रहे थे।"),
            T("They were laughing before you came in.", "நீங்கள் உள்ளே வருவதற்கு முன்பே சிரித்துக்கொண்டிருந்தார்கள்.", "वे आपके आने से पहले से हँस रहे थे।")],
  "expl": [("video", True, T("They were watching something funny on the phone", "போனில் வேடிக்கையான ஒன்றைப் பார்த்தார்கள்", "वे फ़ोन पर कुछ मज़ेदार देख रहे थे")),
           ("joke", True, T("One of them told a joke", "அவர்களில் ஒருவர் நகைச்சுவை சொன்னார்", "उनमें से एक ने चुटकुला सुनाया")),
           ("friends", True, T("They are old friends having a good time", "நல்ல நேரம் கழிக்கும் பழைய நண்பர்கள்", "वे पुराने दोस्त हैं और मज़े कर रहे हैं")),
           ("about_me", True, T("They were laughing at me", "என்னைப் பார்த்துச் சிரித்தார்கள்", "वे मुझ पर हँस रहे थे")),
           ("news", True, T("They got some happy news", "அவர்களுக்கு மகிழ்ச்சியான செய்தி வந்தது", "उन्हें कोई ख़ुशख़बरी मिली")),
           ("started_when_i_came", False, T("They started laughing only when I came in", "நான் வந்ததும்தான் சிரிக்கத் தொடங்கினார்கள்", "मेरे आते ही वे हँसने लगे"))],
  "statements": [(T("Two people laughed.", "இருவர் சிரித்தார்கள்.", "दो लोग हँसे।"), True),
                 (T("They were looking at a phone.", "அவர்கள் போனைப் பார்த்துக்கொண்டிருந்தார்கள்.", "वे फ़ोन देख रहे थे।"), True),
                 (T("They were laughing at my clothes.", "என் உடையைப் பார்த்துச் சிரித்தார்கள்.", "वे मेरे कपड़ों पर हँस रहे थे।"), False),
                 (T("Everyone here thinks I am odd.", "இங்கே எல்லோரும் என்னை வினோதமாக நினைக்கிறார்கள்.", "यहाँ सब मुझे अजीब समझते हैं।"), False)],
  "news": (T("As you pass their table you hear the phone: it is a comedy video of a cat falling off a wall.", "அவர்கள் மேசையைக் கடக்கும்போது போனில் கேட்கிறது: சுவரிலிருந்து பூனை விழும் நகைச்சுவை வீடியோ.", "उनकी मेज़ के पास से गुज़रते हुए आप फ़ोन की आवाज़ सुनते हैं: दीवार से गिरती बिल्ली का मज़ेदार वीडियो।"), ["video", "friends"], ["about_me"]),
  "find_out": [(T("Notice what they are looking at", "அவர்கள் எதைப் பார்க்கிறார்கள் என்று கவனிப்பது", "ध्यान दें कि वे क्या देख रहे हैं"), True),
               (T("Remember they were laughing before you came", "நீங்கள் வருவதற்கு முன்பே சிரித்ததை நினைவில் கொள்வது", "याद रखें कि वे आपके आने से पहले हँस रहे थे"), True),
               (T("Leave the shop without your tea", "டீ குடிக்காமலேயே கடையை விட்டு வெளியேறுவது", "चाय लिए बिना दुकान से चले जाएँ"), False)]},
 {"id": "visit",
  "text": T("Your friend Mohan said he would visit on Sunday. He did not come and did not call.", "ஞாயிற்றுக்கிழமை வருவதாக நண்பர் மோகன் சொன்னார். அவர் வரவுமில்லை, அழைக்கவுமில்லை.", "आपके दोस्त मोहन ने कहा था कि वे रविवार को आएँगे। न वे आए, न फ़ोन किया।"),
  "facts": [T("It rained heavily all of Sunday.", "ஞாயிறு முழுவதும் கனமழை பெய்தது.", "पूरे रविवार तेज़ बारिश हुई।"),
            T("Mohan visits you most months.", "மோகன் பெரும்பாலான மாதங்களில் உங்களைப் பார்க்க வருவார்.", "मोहन लगभग हर महीने आपसे मिलने आते हैं।")],
  "expl": [("rain", True, T("The heavy rain stopped him", "கனமழை அவரைத் தடுத்தது", "तेज़ बारिश की वजह से नहीं आ सके")),
           ("forgot", True, T("He forgot", "அவர் மறந்துவிட்டார்", "वे भूल गए")),
           ("family", True, T("Something came up in his family", "அவர் குடும்பத்தில் ஏதோ வேலை வந்தது", "उनके परिवार में कोई काम आ गया")),
           ("phone", True, T("His phone was not working", "அவர் போன் வேலை செய்யவில்லை", "उनका फ़ोन काम नहीं कर रहा था")),
           ("dislike", True, T("He does not want to see me", "அவர் என்னைப் பார்க்க விரும்பவில்லை", "वे मुझसे मिलना नहीं चाहते")),
           ("never_visits", False, T("He never visits anyone", "அவர் யாரையும் பார்க்கப் போவதே இல்லை", "वे कभी किसी से मिलने नहीं जाते"))],
  "statements": [(T("Mohan did not come on Sunday.", "மோகன் ஞாயிற்றுக்கிழமை வரவில்லை.", "मोहन रविवार को नहीं आए।"), True),
                 (T("It rained all day.", "நாள் முழுவதும் மழை பெய்தது.", "पूरे दिन बारिश हुई।"), True),
                 (T("Mohan is not a real friend.", "மோகன் உண்மையான நண்பர் அல்ல.", "मोहन सच्चे दोस्त नहीं हैं।"), False),
                 (T("Mohan wanted to hurt me.", "மோகன் என்னைக் காயப்படுத்த நினைத்தார்.", "मोहन मुझे दुख पहुँचाना चाहते थे।"), False)],
  "news": (T("On Monday Mohan calls: 'The road near my house flooded and my phone got wet. Can I come next Sunday?'", "திங்கள்கிழமை மோகன் அழைக்கிறார்: 'என் வீட்டருகே சாலையில் வெள்ளம், போனும் நனைந்துவிட்டது. அடுத்த ஞாயிறு வரலாமா?'", "सोमवार को मोहन फ़ोन करते हैं: 'मेरे घर के पास सड़क पर पानी भर गया और फ़ोन भीग गया। क्या अगले रविवार आ सकता हूँ?'"), ["rain", "phone"], ["dislike", "forgot"]),
  "find_out": [(T("Call him and ask if he is all right", "அவரை அழைத்து நலமா என்று கேட்பது", "उन्हें फ़ोन करके पूछें कि वे ठीक हैं"), True),
               (T("Check the news for flooding in his area", "அவர் பகுதியில் வெள்ளம் உள்ளதா என்று செய்தியில் பார்ப்பது", "उनके इलाक़े में बाढ़ की ख़बर देखें"), True),
               (T("Decide never to speak to him again", "இனி அவருடன் பேசவே கூடாது என்று முடிவெடுப்பது", "तय कर लें कि उनसे कभी बात नहीं करेंगे"), False)]},
 {"id": "shop",
  "text": T("At the shop, the shopkeeper serves the person behind you first.", "கடையில், கடைக்காரர் உங்களுக்குப் பின்னால் நின்றவருக்கு முதலில் கொடுக்கிறார்.", "दुकान पर दुकानदार आपके पीछे खड़े व्यक्ति को पहले सामान देता है।"),
  "facts": [T("The person behind you only wanted one small packet.", "பின்னால் நின்றவருக்கு ஒரு சிறு பாக்கெட் மட்டுமே வேண்டும்.", "पीछे वाले व्यक्ति को सिर्फ़ एक छोटा पैकेट चाहिए था।"),
            T("Your list was long and you were still reading it.", "உங்கள் பட்டியல் நீளமானது, நீங்கள் இன்னும் படித்துக்கொண்டிருந்தீர்கள்.", "आपकी सूची लंबी थी और आप अभी उसे पढ़ ही रहे थे।")],
  "expl": [("quick", True, T("He served the quick order first", "விரைவான வாங்குதலை முதலில் முடித்தார்", "उन्होंने छोटा ऑर्डर पहले निपटाया")),
           ("thought_waiting", True, T("He thought I was still deciding", "நான் இன்னும் யோசிக்கிறேன் என்று நினைத்தார்", "उन्हें लगा मैं अभी सोच रहा/रही हूँ")),
           ("regular", True, T("The other person is a regular customer", "அவர் வழக்கமான வாடிக்கையாளர்", "वह व्यक्ति रोज़ का ग्राहक है")),
           ("rude", True, T("The shopkeeper was being unfair to me", "கடைக்காரர் எனக்கு அநியாயம் செய்தார்", "दुकानदार मेरे साथ ग़लत कर रहा था")),
           ("did_not_notice", True, T("He did not notice who came first", "யார் முதலில் வந்தார் என்று அவர் கவனிக்கவில்லை", "उन्होंने ध्यान नहीं दिया कि पहले कौन आया")),
           ("empty_shop", False, T("There was nobody else in the shop", "கடையில் வேறு யாரும் இல்லை", "दुकान में और कोई था ही नहीं"))],
  "statements": [(T("The other person was served first.", "மற்றவருக்கு முதலில் கொடுக்கப்பட்டது.", "दूसरे व्यक्ति को पहले सामान मिला।"), True),
                 (T("I was still reading my list.", "நான் இன்னும் பட்டியலைப் படித்துக்கொண்டிருந்தேன்.", "मैं अभी अपनी सूची पढ़ रहा/रही था/थी।"), True),
                 (T("The shopkeeper dislikes me.", "கடைக்காரருக்கு என்னைப் பிடிக்காது.", "दुकानदार मुझे नापसंद करता है।"), False),
                 (T("Nobody here respects me.", "இங்கே யாரும் என்னை மதிப்பதில்லை.", "यहाँ कोई मेरी इज़्ज़त नहीं करता।"), False)],
  "news": (T("The shopkeeper turns to you: 'Sorry to keep you waiting! He only needed matches. What can I get you?'", "கடைக்காரர் உங்களிடம் திரும்புகிறார்: 'காக்க வைத்ததற்கு மன்னிக்கவும்! அவருக்குத் தீப்பெட்டி மட்டும்தான். உங்களுக்கு என்ன வேண்டும்?'", "दुकानदार आपकी ओर मुड़ता है: 'इंतज़ार कराने के लिए माफ़ कीजिए! उन्हें बस माचिस चाहिए थी। आपको क्या दूँ?'"), ["quick", "thought_waiting"], ["rude"]),
  "find_out": [(T("Say politely, 'I was next, I have a list'", "'அடுத்து நான்தான், என்னிடம் பட்டியல் உள்ளது' என்று மரியாதையாகச் சொல்வது", "शालीनता से कहें, 'अगला मैं था/थी, मेरे पास सूची है'"), True),
               (T("Watch whether he serves you next", "அடுத்து உங்களுக்குக் கொடுக்கிறாரா என்று பார்ப்பது", "देखें कि क्या वह अगला आपको देता है"), True),
               (T("Shout at the shopkeeper", "கடைக்காரரிடம் கத்துவது", "दुकानदार पर चिल्लाएँ"), False)]},
 {"id": "meeting",
  "text": T("In the group session, Priya moves her chair away when you sit next to her.", "குழு அமர்வில், நீங்கள் அருகே உட்கார்ந்ததும் பிரியா தன் நாற்காலியைத் தள்ளி வைக்கிறாள்.", "समूह सत्र में, जब आप प्रिया के पास बैठते हैं तो वह अपनी कुर्सी थोड़ी दूर कर लेती है।"),
  "facts": [T("The fan was blowing straight at her seat.", "மின்விசிறி நேராக அவள் இருக்கை மேல் வீசியது.", "पंखा सीधे उसकी सीट पर चल रहा था।"),
            T("She smiled at you when you came in.", "நீங்கள் உள்ளே வந்தபோது அவள் உங்களைப் பார்த்துச் சிரித்தாள்.", "जब आप अंदर आए तो वह आपको देखकर मुस्कुराई।")],
  "expl": [("fan", True, T("The fan was too strong where she sat", "அவள் இருந்த இடத்தில் விசிறி அதிகமாக இருந்தது", "जहाँ वह बैठी थी वहाँ पंखा ज़्यादा तेज़ था")),
           ("room", True, T("She was making room for me", "எனக்கு இடம் கொடுத்தாள்", "वह मेरे लिए जगह बना रही थी")),
           ("see_board", True, T("She wanted to see the board better", "பலகையை நன்றாகப் பார்க்க விரும்பினாள்", "वह बोर्ड ठीक से देखना चाहती थी")),
           ("avoid", True, T("She did not want to sit near me", "என் அருகே உட்கார அவள் விரும்பவில்லை", "वह मेरे पास नहीं बैठना चाहती थी")),
           ("space", True, T("She likes more space around her", "அவளுக்குச் சுற்றி அதிக இடம் பிடிக்கும்", "उसे अपने आसपास ज़्यादा जगह पसंद है")),
           ("never_met", False, T("She has never seen me before and was frightened", "அவள் என்னை இதுவரை பார்த்ததே இல்லை, பயந்தாள்", "उसने मुझे पहले कभी नहीं देखा था और डर गई"))],
  "statements": [(T("Priya moved her chair.", "பிரியா தன் நாற்காலியைத் தள்ளினாள்.", "प्रिया ने अपनी कुर्सी सरकाई।"), True),
                 (T("The fan was blowing at her seat.", "விசிறி அவள் இருக்கை மேல் வீசியது.", "पंखा उसकी सीट पर चल रहा था।"), True),
                 (T("Priya thinks I smell bad.", "நான் துர்நாற்றம் வீசுவதாகப் பிரியா நினைக்கிறாள்.", "प्रिया को लगता है मुझसे बदबू आती है।"), False),
                 (T("Priya does not want me in the group.", "நான் குழுவில் இருப்பதைப் பிரியா விரும்பவில்லை.", "प्रिया नहीं चाहती कि मैं समूह में रहूँ।"), False)],
  "news": (T("At tea time Priya says: 'That fan was so cold on my neck! Shall we sit together near the window next time?'", "டீ நேரத்தில் பிரியா சொல்கிறாள்: 'அந்த விசிறி என் கழுத்தில் ரொம்பக் குளிராக இருந்தது! அடுத்த முறை ஜன்னல் அருகே சேர்ந்து உட்காரலாமா?'", "चाय के समय प्रिया कहती है: 'वह पंखा मेरी गर्दन पर बहुत ठंडा लग रहा था! अगली बार खिड़की के पास साथ बैठें?'"), ["fan", "space"], ["avoid"]),
  "find_out": [(T("Notice what is near her seat", "அவள் இருக்கை அருகே என்ன உள்ளது என்று கவனிப்பது", "ध्यान दें कि उसकी सीट के पास क्या है"), True),
               (T("Talk to her at tea time", "டீ நேரத்தில் அவளுடன் பேசுவது", "चाय के समय उससे बात करें"), True),
               (T("Stop going to the group", "குழுவுக்குப் போவதை நிறுத்துவது", "समूह में जाना बंद कर दें"), False)]},
]


def L(t):
    return {"en": t[0], "ta": t[1], "hi": t[2]}


out = {"name": {"en": "Everyday moments with others", "ta": "மற்றவர்களுடன் அன்றாடத் தருணங்கள்", "hi": "दूसरों के साथ रोज़मर्रा के पल"}, "situations": []}
for s in S:
    ids = [e[0] for e in s["expl"]]
    assert all(i in ids for i in s["news"][1] + s["news"][2]), s["id"]
    assert not set(s["news"][1]) & set(s["news"][2]), s["id"]
    assert sum(1 for e in s["expl"] if not e[1]) == 1, s["id"]
    out["situations"].append({"id": s["id"], "text": L(s["text"]), "facts": [L(f) for f in s["facts"]],
        "explanations": [{"id": e[0], "fits": e[1], "text": L(e[2])} for e in s["expl"]],
        "statements": [{"text": L(x[0]), "fact": x[1]} for x in s["statements"]],
        "news": {"text": L(s["news"][0]), "fits_after": s["news"][1], "rules_out": s["news"][2]},
        "find_out": [{"text": L(x[0]), "useful": x[1]} for x in s["find_out"]]})
p = pathlib.Path(__file__).resolve().parents[2] / "modules/d7_social/another_explanation/themes/everyday/theme.json"
p.write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
print("wrote", p, len(out["situations"]), "situations")
