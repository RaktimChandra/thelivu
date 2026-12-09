#!/usr/bin/env python3
"""Source for modules/d6_reasoning/household_problem/themes/everyday/theme.json
(Task 6.C Solve the Household Problem).

Eight low-risk everyday problems (client: "missing a bus or an unavailable
ingredient"). Each has five options: four defensible ones and one that does not
solve the problem. There is no single right answer (client design boundary: accept
multiple defensible solutions). Each option shows what would happen. Each problem
has one extra condition that rules some options out (Harder level), and one piece
of news that arrives after the choice (Advanced level, revision).

Run:  python3 tools/content/build_household_problem.py
"""
import json, pathlib

P = [
 {"id": "bus",
  "text": ("You are going to your cousin's house for lunch. You just missed the bus.",
           "நீங்கள் மதிய உணவுக்கு உங்கள் உறவினர் வீட்டுக்குப் போகிறீர்கள். பேருந்தைத் தவறவிட்டீர்கள்.",
           "आप दोपहर के खाने पर अपने रिश्तेदार के घर जा रहे हैं। आपकी बस अभी छूट गई।"),
  "opts": [
   ("wait", True, ("Wait for the next bus and phone to say you will be late", "அடுத்த பேருந்துக்குக் காத்திருந்து, தாமதமாகும் என்று போனில் சொல்வது", "अगली बस का इंतज़ार करें और फ़ोन करके बताएँ कि देर होगी"),
    ("You arrive 30 minutes late, but they know and keep lunch for you.", "30 நிமிடம் தாமதமாகச் சேர்வீர்கள், ஆனால் அவர்களுக்குத் தெரியும், உணவு வைத்திருப்பார்கள்.", "आप 30 मिनट देर से पहुँचेंगे, पर उन्हें पता है और वे खाना रखेंगे।")),
   ("auto", True, ("Take an auto-rickshaw", "ஆட்டோவில் போவது", "ऑटो-रिक्शा से जाएँ"),
    ("You arrive on time, but it costs about 80 rupees.", "நேரத்துக்குச் சேர்வீர்கள், ஆனால் சுமார் 80 ரூபாய் ஆகும்.", "आप समय पर पहुँचेंगे, पर लगभग 80 रुपये लगेंगे।")),
   ("walk", True, ("Walk there", "நடந்து போவது", "पैदल जाएँ"),
    ("It is free, but it takes 45 minutes and you may be tired.", "செலவு இல்லை, ஆனால் 45 நிமிடம் ஆகும், களைப்பாக இருக்கலாம்.", "पैसे नहीं लगेंगे, पर 45 मिनट लगेंगे और थकान हो सकती है।")),
   ("ask_lift", True, ("Ask your cousin to pick you up on their scooter", "உறவினரை ஸ்கூட்டரில் வந்து அழைத்துப் போகச் சொல்வது", "रिश्तेदार से स्कूटर पर लेने आने को कहें"),
    ("You get there safely, but they have to leave their cooking.", "பாதுகாப்பாகச் சேர்வீர்கள், ஆனால் அவர் சமையலை விட்டு வர வேண்டும்.", "आप आराम से पहुँचेंगे, पर उन्हें खाना बनाना छोड़कर आना होगा।")),
   ("give_up", False, ("Go back home and do not tell anyone", "யாரிடமும் சொல்லாமல் வீட்டுக்குத் திரும்புவது", "किसी को बताए बिना घर लौट जाएँ"),
    ("Your cousin waits and worries, and the visit does not happen.", "உறவினர் காத்திருந்து கவலைப்படுவார், சந்திப்பு நடக்காது.", "रिश्तेदार इंतज़ार करेंगे और चिंता करेंगे, और मिलना नहीं होगा।"))],
  "constraint": (("You have only 30 rupees with you.", "உங்களிடம் 30 ரூபாய் மட்டுமே உள்ளது.", "आपके पास सिर्फ़ 30 रुपये हैं।"), ["auto"]),
  "news": (("News: the next bus is cancelled today.", "செய்தி: அடுத்த பேருந்து இன்று ரத்து.", "ख़बर: अगली बस आज रद्द है।"), ["wait"])},
 {"id": "tamarind",
  "text": ("You are making sambar for lunch and find there is no tamarind.",
           "மதியத்துக்குச் சாம்பார் செய்கிறீர்கள், புளி இல்லை என்று தெரிகிறது.",
           "आप दोपहर के लिए सांभर बना रहे हैं और पता चलता है कि इमली नहीं है।"),
  "opts": [
   ("tomato", True, ("Use tomatoes instead", "அதற்குப் பதில் தக்காளி பயன்படுத்துவது", "उसकी जगह टमाटर डालें"),
    ("The sambar tastes a little different, but lunch is ready on time.", "சாம்பார் சுவை சற்று மாறும், ஆனால் மதிய உணவு நேரத்துக்குத் தயார்.", "सांभर का स्वाद थोड़ा अलग होगा, पर खाना समय पर तैयार होगा।")),
   ("neighbour", True, ("Borrow some from your neighbour", "பக்கத்து வீட்டில் கொஞ்சம் கடன் வாங்குவது", "पड़ोसी से थोड़ी उधार लें"),
    ("The sambar tastes as usual, if the neighbour is at home.", "பக்கத்து வீட்டார் இருந்தால், சாம்பார் வழக்கமான சுவையில் இருக்கும்.", "अगर पड़ोसी घर पर हैं, तो सांभर हमेशा जैसा बनेगा।")),
   ("shop", True, ("Walk to the shop and buy some", "கடைக்கு நடந்து போய் வாங்குவது", "दुकान जाकर ख़रीद लें"),
    ("It takes 20 minutes, so lunch is a little late.", "20 நிமிடம் ஆகும், அதனால் மதிய உணவு சற்றுத் தாமதமாகும்.", "20 मिनट लगेंगे, तो खाना थोड़ा देर से बनेगा।")),
   ("other_dish", True, ("Make a different dish, like rasam with lemon", "எலுமிச்சை ரசம் போன்ற வேறு உணவு செய்வது", "कुछ और बनाएँ, जैसे नींबू वाला रसम"),
    ("Lunch is ready on time, but it is not what you planned.", "மதிய உணவு நேரத்துக்குத் தயார், ஆனால் திட்டமிட்டது அல்ல.", "खाना समय पर बनेगा, पर वह नहीं जो सोचा था।")),
   ("throw", False, ("Stop cooking and throw the vegetables away", "சமையலை நிறுத்தி காய்கறிகளைக் கொட்டிவிடுவது", "खाना बनाना छोड़कर सब्ज़ियाँ फेंक दें"),
    ("Food is wasted and there is no lunch.", "உணவு வீணாகும், மதிய உணவு இருக்காது.", "खाना बर्बाद होगा और दोपहर का खाना नहीं होगा।"))],
  "constraint": (("It is 9 at night and the shops are closed.", "இரவு 9 மணி, கடைகள் மூடியுள்ளன.", "रात के 9 बजे हैं और दुकानें बंद हैं।"), ["shop"]),
  "news": (("News: your neighbour has gone out for the day.", "செய்தி: பக்கத்து வீட்டார் நாள் முழுவதும் வெளியே போயிருக்கிறார்.", "ख़बर: पड़ोसी आज पूरे दिन के लिए बाहर गए हैं।"), ["neighbour"])},
 {"id": "phone",
  "text": ("Your phone battery is almost empty, and you need to call home this evening.",
           "உங்கள் போனில் சார்ஜ் கிட்டத்தட்டத் தீர்ந்துவிட்டது, இன்று மாலை வீட்டுக்குப் போன் செய்ய வேண்டும்.",
           "आपके फ़ोन की बैटरी लगभग ख़त्म है, और आज शाम घर फ़ोन करना है।"),
  "opts": [
   ("shop_charge", True, ("Pay a shop to charge it", "கடையில் பணம் கொடுத்துச் சார்ஜ் செய்வது", "दुकान पर पैसे देकर चार्ज कराएँ"),
    ("The phone is charged in an hour; it costs 10 rupees.", "ஒரு மணி நேரத்தில் சார்ஜ் ஆகும்; 10 ரூபாய் ஆகும்.", "एक घंटे में चार्ज होगा; 10 रुपये लगेंगे।")),
   ("friend_call", True, ("Ask a friend to call home for you", "உங்களுக்காக வீட்டுக்குப் போன் செய்ய நண்பரிடம் கேட்பது", "किसी दोस्त से कहें कि आपके घर फ़ोन कर दे"),
    ("Your family gets the message, but you do not talk to them yourself.", "குடும்பத்துக்குச் செய்தி போகும், ஆனால் நீங்களே பேச மாட்டீர்கள்.", "घरवालों को संदेश मिल जाएगा, पर आप ख़ुद बात नहीं करेंगे।")),
   ("borrow", True, ("Borrow someone's phone for a short call", "சிறிது நேரம் பேச ஒருவரின் போனை வாங்குவது", "छोटी सी बात के लिए किसी का फ़ोन माँग लें"),
    ("You talk to your family, if someone lends you a phone.", "யாராவது போன் கொடுத்தால், குடும்பத்துடன் பேசுவீர்கள்.", "अगर कोई फ़ोन दे, तो आप घरवालों से बात कर लेंगे।")),
   ("save", True, ("Switch the phone off now and turn it on only for the call", "இப்போது போனை அணைத்து, பேசும்போது மட்டும் இயக்குவது", "अभी फ़ोन बंद कर दें और सिर्फ़ बात करने के लिए चालू करें"),
    ("There may be just enough battery for a short call.", "சிறு அழைப்புக்குப் போதுமான சார்ஜ் இருக்கலாம்.", "छोटी सी बात भर की बैटरी शायद बच जाएगी।")),
   ("nothing", False, ("Keep using the phone for videos and hope it lasts", "வீடியோ பார்த்துக்கொண்டே இருந்து, தீராது என்று நம்புவது", "वीडियो देखते रहें और उम्मीद करें कि बैटरी चलेगी"),
    ("The battery runs out before the evening.", "மாலைக்கு முன் சார்ஜ் தீர்ந்துவிடும்.", "शाम से पहले बैटरी ख़त्म हो जाएगी।"))],
  "constraint": (("You have no money with you today.", "இன்று உங்களிடம் பணம் இல்லை.", "आज आपके पास पैसे नहीं हैं।"), ["shop_charge"]),
  "news": (("News: your friend has already left for home.", "செய்தி: உங்கள் நண்பர் ஏற்கெனவே வீட்டுக்குப் போய்விட்டார்.", "ख़बर: आपका दोस्त पहले ही घर चला गया है।"), ["friend_call"])},
 {"id": "rain",
  "text": ("It is raining hard and you have no umbrella. You need milk for evening tea.",
           "கனமழை பெய்கிறது, உங்களிடம் குடை இல்லை. மாலை டீக்குப் பால் வேண்டும்.",
           "तेज़ बारिश हो रही है और आपके पास छाता नहीं है। शाम की चाय के लिए दूध चाहिए।"),
  "opts": [
   ("wait_rain", True, ("Wait until the rain stops", "மழை நிற்கும் வரை காத்திருப்பது", "बारिश रुकने तक इंतज़ार करें"),
    ("You stay dry, but tea may be late.", "நனைய மாட்டீர்கள், ஆனால் டீ தாமதமாகலாம்.", "आप भीगेंगे नहीं, पर चाय देर से बन सकती है।")),
   ("borrow_umbrella", True, ("Borrow an umbrella from a neighbour", "பக்கத்து வீட்டில் குடை வாங்குவது", "पड़ोसी से छाता माँग लें"),
    ("You get the milk now and stay mostly dry.", "இப்போதே பால் வாங்குவீர்கள், பெரும்பாலும் நனைய மாட்டீர்கள்.", "आप अभी दूध ले आएँगे और ज़्यादा नहीं भीगेंगे।")),
   ("black_tea", True, ("Make tea without milk today", "இன்று பால் இல்லாமல் டீ போடுவது", "आज बिना दूध की चाय बना लें"),
    ("No need to go out, but the tea tastes different.", "வெளியே போக வேண்டாம், ஆனால் டீ சுவை மாறும்.", "बाहर नहीं जाना पड़ेगा, पर चाय का स्वाद अलग होगा।")),
   ("raincoat", True, ("Wear a raincoat or cover your head with a plastic sheet", "மழைக்கோட்டு அணிவது அல்லது பிளாஸ்டிக் தாளால் தலையை மூடுவது", "रेनकोट पहनें या सिर पर प्लास्टिक डाल लें"),
    ("You get the milk now, but your clothes may get a bit wet.", "இப்போதே பால் வாங்குவீர்கள், ஆனால் உடை சற்று நனையலாம்.", "आप अभी दूध ले आएँगे, पर कपड़े थोड़े भीग सकते हैं।")),
   ("soaked", False, ("Run out in the heavy rain without any cover", "எந்த மறைப்பும் இல்லாமல் கனமழையில் ஓடுவது", "बिना कुछ ओढ़े तेज़ बारिश में भाग जाएँ"),
    ("You get completely wet and the milk packet may tear.", "முழுதும் நனைவீர்கள், பால் பாக்கெட் கிழியலாம்.", "आप पूरे भीग जाएँगे और दूध का पैकेट फट सकता है।"))],
  "constraint": (("Guests are coming for tea in 30 minutes.", "30 நிமிடத்தில் விருந்தினர் டீக்கு வருகிறார்கள்.", "30 मिनट में मेहमान चाय पर आ रहे हैं।"), ["wait_rain"]),
  "news": (("News: your neighbour's umbrella is broken.", "செய்தி: பக்கத்து வீட்டுக் குடை உடைந்துவிட்டது.", "ख़बर: पड़ोसी का छाता टूटा हुआ है।"), ["borrow_umbrella"])},
 {"id": "key",
  "text": ("You come home and cannot find your house key. Your brother has a spare key.",
           "வீட்டுக்கு வந்தீர்கள், சாவியைக் காணவில்லை. உங்கள் சகோதரரிடம் மாற்றுச் சாவி உள்ளது.",
           "आप घर आए और चाबी नहीं मिल रही। आपके भाई के पास दूसरी चाबी है।"),
  "opts": [
   ("call_brother", True, ("Call your brother and ask him to bring the spare key", "சகோதரருக்குப் போன் செய்து மாற்றுச் சாவி கொண்டு வரச் சொல்வது", "भाई को फ़ोन करके दूसरी चाबी लाने को कहें"),
    ("You get in when he arrives, maybe in an hour.", "அவர் வந்ததும் உள்ளே போவீர்கள், ஒருவேளை ஒரு மணி நேரத்தில்.", "उनके आने पर आप अंदर जा पाएँगे, शायद एक घंटे में।")),
   ("retrace", True, ("Walk back the way you came and look for the key", "வந்த வழியே திரும்பிச் சென்று சாவியைத் தேடுவது", "जिस रास्ते से आए, उसी पर वापस जाकर चाबी ढूँढें"),
    ("You may find it, but it could take time.", "கிடைக்கலாம், ஆனால் நேரம் ஆகலாம்.", "मिल सकती है, पर समय लग सकता है।")),
   ("locksmith", True, ("Call a locksmith", "பூட்டு திறப்பவரை அழைப்பது", "ताला खोलने वाले को बुलाएँ"),
    ("You get in quickly, but it costs about 300 rupees.", "விரைவாக உள்ளே போவீர்கள், ஆனால் சுமார் 300 ரூபாய் ஆகும்.", "आप जल्दी अंदर जाएँगे, पर लगभग 300 रुपये लगेंगे।")),
   ("neighbour_wait", True, ("Wait at a neighbour's house until someone comes", "யாராவது வரும் வரை பக்கத்து வீட்டில் காத்திருப்பது", "किसी के आने तक पड़ोसी के घर इंतज़ार करें"),
    ("You are safe and comfortable, but you depend on others' time.", "பாதுகாப்பாக, வசதியாக இருப்பீர்கள், ஆனால் மற்றவர்களின் நேரத்தைச் சார்ந்திருப்பீர்கள்.", "आप सुरक्षित और आराम से रहेंगे, पर दूसरों के समय पर निर्भर रहेंगे।")),
   ("break_in", False, ("Break a window to get in", "உள்ளே போக ஜன்னலை உடைப்பது", "अंदर जाने के लिए खिड़की तोड़ दें"),
    ("You may get hurt, and the window has to be repaired.", "காயம் படலாம், ஜன்னலையும் சரிசெய்ய வேண்டும்.", "चोट लग सकती है, और खिड़की ठीक करानी पड़ेगी।"))],
  "constraint": (("It is late at night; no locksmith is open.", "இரவு நேரம்; பூட்டு திறப்பவர் யாரும் இல்லை.", "रात हो चुकी है; कोई ताला खोलने वाला नहीं मिलेगा।"), ["locksmith"]),
  "news": (("News: your brother is out of town until tomorrow.", "செய்தி: உங்கள் சகோதரர் நாளை வரை ஊரில் இல்லை.", "ख़बर: आपके भाई कल तक शहर से बाहर हैं।"), ["call_brother"])},
 {"id": "gas",
  "text": ("The gas cylinder runs out while you are cooking dinner.",
           "இரவு உணவு சமைக்கும்போது கேஸ் சிலிண்டர் தீர்ந்துவிட்டது.",
           "रात का खाना बनाते समय गैस सिलेंडर ख़त्म हो गया।"),
  "opts": [
   ("induction", True, ("Finish cooking on the electric stove", "மின் அடுப்பில் சமையலை முடிப்பது", "बिजली वाले चूल्हे पर खाना पूरा करें"),
    ("Dinner is ready a little late; book a new cylinder tomorrow.", "இரவு உணவு சற்றுத் தாமதமாகத் தயார்; நாளை புதிய சிலிண்டர் பதிவு செய்யலாம்.", "खाना थोड़ा देर से बनेगा; कल नया सिलेंडर बुक करें।")),
   ("buy_food", True, ("Buy dinner from a nearby hotel", "அருகிலுள்ள உணவகத்தில் இரவு உணவு வாங்குவது", "पास के होटल से खाना ले आएँ"),
    ("Dinner is easy tonight, but it costs money.", "இன்றிரவு எளிதாக முடியும், ஆனால் பணம் செலவாகும்.", "आज रात आसानी होगी, पर पैसे लगेंगे।")),
   ("neighbour_cook", True, ("Ask a neighbour if you can finish cooking on their stove", "பக்கத்து வீட்டு அடுப்பில் சமையலை முடிக்கலாமா என்று கேட்பது", "पड़ोसी से पूछें कि क्या उनके चूल्हे पर खाना पूरा कर सकते हैं"),
    ("Dinner gets done, if the neighbour agrees.", "பக்கத்து வீட்டார் ஒப்புக்கொண்டால் சமையல் முடியும்.", "पड़ोसी मान जाएँ तो खाना बन जाएगा।")),
   ("cold_meal", True, ("Have a simple meal that needs no cooking", "சமைக்கத் தேவையில்லாத எளிய உணவு சாப்பிடுவது", "ऐसा सादा खाना खाएँ जिसे पकाना न पड़े"),
    ("You eat on time, but it is a lighter meal.", "நேரத்துக்குச் சாப்பிடுவீர்கள், ஆனால் லேசான உணவு.", "आप समय पर खाएँगे, पर खाना हल्का होगा।")),
   ("skip", False, ("Skip dinner and do not book a new cylinder", "இரவு உணவைத் தவிர்த்து, புதிய சிலிண்டர் பதிவு செய்யாமல் இருப்பது", "खाना छोड़ दें और नया सिलेंडर भी बुक न करें"),
    ("You go hungry, and the same problem comes back tomorrow.", "பசியோடு இருப்பீர்கள், நாளையும் இதே பிரச்சினை வரும்.", "आप भूखे रहेंगे, और कल फिर यही दिक़्क़त होगी।"))],
  "constraint": (("You do not have an electric stove.", "உங்களிடம் மின் அடுப்பு இல்லை.", "आपके पास बिजली वाला चूल्हा नहीं है।"), ["induction"]),
  "news": (("News: the hotel nearby is closed today.", "செய்தி: அருகிலுள்ள உணவகம் இன்று மூடியுள்ளது.", "ख़बर: पास का होटल आज बंद है।"), ["buy_food"])},
 {"id": "clash",
  "text": ("A friend is visiting at 11, and you also need to collect rations at 11.",
           "நண்பர் 11 மணிக்கு வருகிறார், அதே 11 மணிக்கு ரேஷன் வாங்கவும் வேண்டும்.",
           "एक दोस्त 11 बजे आ रहा है, और 11 बजे ही राशन भी लेना है।"),
  "opts": [
   ("friend_later", True, ("Ask your friend to come at 1 instead", "நண்பரை 1 மணிக்கு வரச் சொல்வது", "दोस्त से 1 बजे आने को कहें"),
    ("You do both, if your friend can change the time.", "நண்பர் நேரத்தை மாற்ற முடிந்தால், இரண்டையும் செய்வீர்கள்.", "अगर दोस्त समय बदल सके, तो आप दोनों काम कर लेंगे।")),
   ("ration_later", True, ("Collect the rations on another day", "வேறொரு நாள் ரேஷன் வாங்குவது", "राशन किसी और दिन ले लें"),
    ("You meet your friend, if the shop is open on other days.", "மற்ற நாட்களில் கடை திறந்திருந்தால், நண்பரைச் சந்திப்பீர்கள்.", "अगर दुकान दूसरे दिन खुली हो, तो आप दोस्त से मिल लेंगे।")),
   ("family_ration", True, ("Ask a family member to collect the rations", "ரேஷன் வாங்கக் குடும்பத்தில் ஒருவரிடம் கேட்பது", "परिवार के किसी सदस्य से राशन लाने को कहें"),
    ("Both happen, but someone else gives their time.", "இரண்டும் நடக்கும், ஆனால் வேறொருவர் நேரம் செலவிடுவார்.", "दोनों काम होंगे, पर किसी और को समय देना पड़ेगा।")),
   ("together", True, ("Meet your friend at the ration shop and walk back together", "நண்பரை ரேஷன் கடையில் சந்தித்து, சேர்ந்து நடந்து வருவது", "दोस्त से राशन की दुकान पर मिलें और साथ लौटें"),
    ("Both happen, but your friend has to wait in the queue with you.", "இரண்டும் நடக்கும், ஆனால் நண்பர் உங்களுடன் வரிசையில் காத்திருக்க வேண்டும்.", "दोनों काम होंगे, पर दोस्त को आपके साथ लाइन में रुकना पड़ेगा।")),
   ("forget", False, ("Do neither and stay in bed", "எதையும் செய்யாமல் படுத்திருப்பது", "कुछ न करें और बिस्तर पर पड़े रहें"),
    ("Your friend finds the door shut, and there are no rations this week.", "நண்பர் கதவு மூடியிருப்பதைப் பார்ப்பார், இந்த வாரம் ரேஷன் இருக்காது.", "दोस्त को दरवाज़ा बंद मिलेगा, और इस हफ़्ते राशन नहीं होगा।"))],
  "constraint": (("This week the ration shop is open only today.", "இந்த வாரம் ரேஷன் கடை இன்று மட்டுமே திறந்திருக்கும்.", "इस हफ़्ते राशन की दुकान सिर्फ़ आज खुली है।"), ["ration_later"]),
  "news": (("News: your friend can only come at 11 today.", "செய்தி: உங்கள் நண்பர் இன்று 11 மணிக்கு மட்டுமே வர முடியும்.", "ख़बर: आपका दोस्त आज सिर्फ़ 11 बजे ही आ सकता है।"), ["friend_later"])},
 {"id": "tv",
  "text": ("The TV stops working just before your favourite programme.",
           "உங்களுக்குப் பிடித்த நிகழ்ச்சிக்குச் சற்று முன் தொலைக்காட்சி வேலை செய்யவில்லை.",
           "आपके पसंदीदा कार्यक्रम से ठीक पहले टीवी बंद हो गया।"),
  "opts": [
   ("check", True, ("Check the plug and the remote's batteries", "பிளக்கையும் ரிமோட் பேட்டரிகளையும் சரிபார்ப்பது", "प्लग और रिमोट की बैटरी जाँचें"),
    ("Often this fixes it in a few minutes.", "பெரும்பாலும் சில நிமிடங்களில் சரியாகிவிடும்.", "अक्सर कुछ ही मिनट में ठीक हो जाता है।")),
   ("cable", True, ("Call the cable operator", "கேபிள் ஆபரேட்டரை அழைப்பது", "केबल वाले को फ़ोन करें"),
    ("They can tell you if the problem is on their side.", "பிரச்சினை அவர்கள் பக்கம் என்றால் சொல்வார்கள்.", "अगर दिक़्क़त उनकी तरफ़ से है, तो वे बता देंगे।")),
   ("relative", True, ("Watch it at a relative's house nearby", "அருகிலுள்ள உறவினர் வீட்டில் பார்ப்பது", "पास के किसी रिश्तेदार के घर देख लें"),
    ("You see the programme, if they are at home.", "அவர்கள் வீட்டில் இருந்தால் நிகழ்ச்சியைப் பார்ப்பீர்கள்.", "अगर वे घर पर हों, तो आप कार्यक्रम देख लेंगे।")),
   ("phone_watch", True, ("Watch it later on the phone", "பிறகு போனில் பார்ப்பது", "बाद में फ़ोन पर देख लें"),
    ("You see it later, on a small screen.", "பிறகு, சிறிய திரையில் பார்ப்பீர்கள்.", "आप इसे बाद में छोटी स्क्रीन पर देखेंगे।")),
   ("hit", False, ("Hit the TV until it works", "வேலை செய்யும் வரை டிவியை அடிப்பது", "टीवी को तब तक मारें जब तक चल न जाए"),
    ("The TV may break for good.", "டிவி முழுதும் பழுதாகலாம்.", "टीवी हमेशा के लिए ख़राब हो सकता है।"))],
  "constraint": (("Your phone has no balance for calls.", "உங்கள் போனில் அழைக்க பேலன்ஸ் இல்லை.", "आपके फ़ोन में कॉल के लिए बैलेंस नहीं है।"), ["cable"]),
  "news": (("News: your relative's family has gone to a wedding.", "செய்தி: உங்கள் உறவினர் குடும்பம் கல்யாணத்துக்குப் போயிருக்கிறது.", "ख़बर: आपके रिश्तेदार का परिवार शादी में गया है।"), ["relative"])},
]


def L(t):
    return {"en": t[0], "ta": t[1], "hi": t[2]}


out = {"name": {"en": "Everyday problems", "ta": "அன்றாடப் பிரச்சினைகள்", "hi": "रोज़मर्रा की दिक़्क़तें"}, "problems": []}
for p in P:
    assert len(p["opts"]) == 5 and sum(1 for o in p["opts"] if not o[1]) == 1, p["id"]
    ids = [o[0] for o in p["opts"]]
    for r in p["constraint"][1] + p["news"][1]:
        assert r in ids, (p["id"], r)
    assert not set(p["constraint"][1]) & set(p["news"][1]), p["id"]
    out["problems"].append({
        "id": p["id"], "text": L(p["text"]),
        "options": [{"id": o[0], "ok": o[1], "text": L(o[2]), "then": L(o[3])} for o in p["opts"]],
        "constraint": {"text": L(p["constraint"][0]), "rules_out": p["constraint"][1]},
        "news": {"text": L(p["news"][0]), "rules_out": p["news"][1]},
    })
path = pathlib.Path(__file__).resolve().parents[2] / "modules/d6_reasoning/household_problem/themes/everyday/theme.json"
path.write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
print("wrote", path, len(out["problems"]), "problems")
