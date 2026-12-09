#!/usr/bin/env python3
"""Source for modules/d7_social/what_they_mean/themes/everyday/theme.json
(Task 7.B What Might They Mean?).

Short everyday exchanges: requests, offers and polite refusals. Four kinds, one per
difficulty step: explicit, indirect, context-dependent, and several plausible
meanings. No sarcasm (client design boundary: sarcasm should not be an early level).

Each line is split into chunks (the same number of chunks in every language, in
matching order) so the patient can tap the words that carry the meaning; `cue`
lists the chunk indexes that do. Options: `ok` marks the meaning(s) supported.

Run:  python3 tools/content/build_what_they_mean.py
"""
import json, pathlib

def T(en, ta, hi):
    return (en, ta, hi)

ITEMS = [
 # ---------------------------------------------------------------- explicit
 {"kind": "explicit", "who": T("Meena", "மீனா", "मीना"),
  "ctx": T("Meena and you are eating lunch.", "நீங்களும் மீனாவும் மதிய உணவு சாப்பிடுகிறீர்கள்.", "आप और मीना दोपहर का खाना खा रहे हैं।"),
  "line": [T("Can you please", "தயவுசெய்து", "क्या आप"), T("pass me the salt?", "உப்பைக் கொடுக்க முடியுமா?", "मुझे नमक दे सकते हैं?")], "cue": [1],
  "q": T("What does Meena want?", "மீனா என்ன விரும்புகிறாள்?", "मीना क्या चाहती है?"),
  "opts": [(T("She wants the salt", "அவளுக்கு உப்பு வேண்டும்", "उसे नमक चाहिए"), True), (T("She thinks the food has too much salt", "உணவில் உப்பு அதிகம் என்று நினைக்கிறாள்", "उसे लगता है खाने में नमक ज़्यादा है"), False), (T("She wants you to stop eating", "நீங்கள் சாப்பிடுவதை நிறுத்த வேண்டும் என்கிறாள்", "वह चाहती है कि आप खाना बंद करें"), False)]},
 {"kind": "explicit", "who": T("Ravi", "ரவி", "रवि"),
  "ctx": T("You visit your neighbour Ravi.", "பக்கத்து வீட்டு ரவியைப் பார்க்கப் போகிறீர்கள்.", "आप पड़ोसी रवि से मिलने जाते हैं।"),
  "line": [T("Would you like", "உங்களுக்கு", "क्या आप"), T("a cup of tea?", "ஒரு கப் டீ வேண்டுமா?", "एक कप चाय लेंगे?")], "cue": [0, 1],
  "q": T("What is Ravi doing?", "ரவி என்ன செய்கிறார்?", "रवि क्या कर रहे हैं?"),
  "opts": [(T("Offering you tea", "உங்களுக்கு டீ தருகிறார்", "आपको चाय पूछ रहे हैं"), True), (T("Asking you to make tea", "உங்களை டீ போடச் சொல்கிறார்", "आपसे चाय बनाने को कह रहे हैं"), False), (T("Telling you to leave", "உங்களைப் போகச் சொல்கிறார்", "आपसे जाने को कह रहे हैं"), False)]},
 {"kind": "explicit", "who": T("Kavya", "காவ்யா", "काव्या"),
  "ctx": T("You invite Kavya to a film on Sunday.", "ஞாயிற்றுக்கிழமை படத்துக்கு காவ்யாவை அழைக்கிறீர்கள்.", "आप काव्या को रविवार को फ़िल्म के लिए बुलाते हैं।"),
  "line": [T("No, thank you,", "வேண்டாம், நன்றி,", "नहीं, धन्यवाद,"), T("I don't want to go.", "நான் வர விரும்பவில்லை.", "मैं नहीं जाना चाहती।")], "cue": [0, 1],
  "q": T("What does Kavya mean?", "காவ்யா என்ன சொல்கிறாள்?", "काव्या का क्या मतलब है?"),
  "opts": [(T("She will not come", "அவள் வரமாட்டாள்", "वह नहीं आएगी"), True), (T("She will come later", "அவள் பிறகு வருவாள்", "वह बाद में आएगी"), False), (T("She wants a different film", "அவளுக்கு வேறு படம் வேண்டும்", "उसे दूसरी फ़िल्म चाहिए"), False)]},
 {"kind": "explicit", "who": T("Mr. Kumar", "திரு. குமார்", "श्री कुमार"),
  "ctx": T("You are carrying heavy bags up the stairs.", "கனமான பைகளைப் படிக்கட்டில் தூக்கிச் செல்கிறீர்கள்.", "आप भारी थैले सीढ़ियों पर ले जा रहे हैं।"),
  "line": [T("Let me", "நான்", "लाइए,"), T("carry one bag for you.", "ஒரு பையைத் தூக்கி வருகிறேன்.", "एक थैला मैं उठा लेता हूँ।")], "cue": [0, 1],
  "q": T("What is Mr. Kumar doing?", "திரு. குமார் என்ன செய்கிறார்?", "श्री कुमार क्या कर रहे हैं?"),
  "opts": [(T("Offering to help", "உதவ முன்வருகிறார்", "मदद की पेशकश कर रहे हैं"), True), (T("Asking you for help", "உங்களிடம் உதவி கேட்கிறார்", "आपसे मदद माँग रहे हैं"), False), (T("Complaining about the bags", "பைகளைப் பற்றிக் குறை சொல்கிறார்", "थैलों की शिकायत कर रहे हैं"), False)]},
 {"kind": "explicit", "who": T("Divya", "திவ்யா", "दिव्या"),
  "ctx": T("Divya is at the shop counter with you.", "கடை கவுண்டரில் திவ்யா உங்களுடன் இருக்கிறாள்.", "दुकान के काउंटर पर दिव्या आपके साथ है।"),
  "line": [T("Please wait here", "தயவுசெய்து இங்கே காத்திருங்கள்", "कृपया यहीं रुकिए"), T("while I get my bag.", "நான் என் பையை எடுத்து வருகிறேன்.", "जब तक मैं अपना थैला लाती हूँ।")], "cue": [0],
  "q": T("What does Divya want you to do?", "திவ்யா உங்களை என்ன செய்யச் சொல்கிறாள்?", "दिव्या आपसे क्या चाहती है?"),
  "opts": [(T("Wait for her", "அவளுக்காகக் காத்திருக்க", "उसका इंतज़ार करें"), True), (T("Go home without her", "அவள் இல்லாமல் வீட்டுக்குப் போக", "उसके बिना घर चले जाएँ"), False), (T("Bring her bag", "அவள் பையைக் கொண்டு வர", "उसका थैला लाएँ"), False)]},
 # ---------------------------------------------------------------- indirect
 {"kind": "indirect", "who": T("Lakshmi", "லட்சுமி", "लक्ष्मी"),
  "ctx": T("You are sitting next to an open window. Lakshmi is wearing a thin shawl.", "நீங்கள் திறந்த ஜன்னல் அருகே உட்கார்ந்திருக்கிறீர்கள். லட்சுமி மெல்லிய சால்வை அணிந்திருக்கிறாள்.", "आप खुली खिड़की के पास बैठे हैं। लक्ष्मी ने पतली शॉल ओढ़ी है।"),
  "line": [T("It's getting", "கொஞ்சம்", "थोड़ी"), T("a bit cold in here.", "குளிராக இருக்கிறது இங்கே.", "ठंड हो रही है यहाँ।")], "cue": [1],
  "q": T("What might Lakshmi be asking for?", "லட்சுமி எதைக் கேட்கக்கூடும்?", "लक्ष्मी शायद क्या चाहती है?"),
  "opts": [(T("For the window to be closed", "ஜன்னலை மூட", "खिड़की बंद हो जाए"), True), (T("For a cold drink", "குளிர்பானம்", "कोई ठंडा पेय"), False), (T("For you to go outside", "நீங்கள் வெளியே போக", "आप बाहर चले जाएँ"), False)]},
 {"kind": "indirect", "who": T("Suresh", "சுரேஷ்", "सुरेश"),
  "ctx": T("Your neighbour Suresh knows you need vegetables but your leg hurts.", "உங்களுக்குக் காய்கறி வேண்டும், ஆனால் கால் வலிக்கிறது என்று பக்கத்து வீட்டு சுரேஷுக்குத் தெரியும்.", "पड़ोसी सुरेश जानते हैं कि आपको सब्ज़ी चाहिए पर आपके पैर में दर्द है।"),
  "line": [T("I'm going to the market", "நான் சந்தைக்குப் போகிறேன்", "मैं बाज़ार जा रहा हूँ"), T("anyway.", "எப்படியும்.", "वैसे भी।")], "cue": [0, 1],
  "q": T("What might Suresh mean?", "சுரேஷ் என்ன சொல்ல வருகிறார்?", "सुरेश का क्या मतलब हो सकता है?"),
  "opts": [(T("He is offering to buy your vegetables", "உங்கள் காய்கறிகளை வாங்கித் தர முன்வருகிறார்", "वह आपकी सब्ज़ी लाने की पेशकश कर रहे हैं"), True), (T("He wants you to come with him", "நீங்களும் வர வேண்டும் என்கிறார்", "वह चाहते हैं आप भी साथ चलें"), False), (T("He is asking for money", "பணம் கேட்கிறார்", "वह पैसे माँग रहे हैं"), False)]},
 {"kind": "indirect", "who": T("Anjali", "அஞ்சலி", "अंजलि"),
  "ctx": T("You ask Anjali to come to a wedding this evening.", "இன்று மாலை ஒரு கல்யாணத்துக்கு வருமாறு அஞ்சலியை அழைக்கிறீர்கள்.", "आप अंजलि को आज शाम एक शादी में चलने को कहते हैं।"),
  "line": [T("I have a lot of work", "எனக்கு நிறைய வேலை இருக்கிறது", "मुझे बहुत काम है"), T("this evening.", "இன்று மாலை.", "आज शाम।")], "cue": [0],
  "q": T("What does Anjali most likely mean?", "அஞ்சலி பெரும்பாலும் என்ன சொல்கிறாள்?", "अंजलि का सबसे संभावित मतलब क्या है?"),
  "opts": [(T("She cannot come", "அவளால் வர முடியாது", "वह नहीं आ सकती"), True), (T("She wants help with her work", "வேலையில் உதவி வேண்டும்", "उसे काम में मदद चाहिए"), False), (T("She will come after work at night", "இரவு வேலை முடிந்து வருவாள்", "वह रात को काम के बाद आएगी"), False)]},
 {"kind": "indirect", "who": T("Mohan", "மோகன்", "मोहन"),
  "ctx": T("Mohan is trying to read. You have the TV on loud.", "மோகன் படிக்க முயல்கிறான். நீங்கள் டிவியைச் சத்தமாக வைத்திருக்கிறீர்கள்.", "मोहन पढ़ने की कोशिश कर रहा है। आपने टीवी तेज़ आवाज़ में चलाया है।"),
  "line": [T("Is the TV", "டிவி", "क्या टीवी"), T("very loud, or is it just me?", "ரொம்பச் சத்தமா, இல்லை எனக்கு மட்டும்தானா?", "बहुत तेज़ है, या सिर्फ़ मुझे लग रहा है?")], "cue": [1],
  "q": T("What might Mohan want?", "மோகன் என்ன விரும்பக்கூடும்?", "मोहन शायद क्या चाहता है?"),
  "opts": [(T("For the TV to be turned down", "டிவி சத்தத்தைக் குறைக்க", "टीवी की आवाज़ कम हो"), True), (T("To know if you can hear well", "உங்களுக்கு நன்றாகக் கேட்கிறதா என்று அறிய", "जानना कि आपको ठीक सुनाई देता है"), False), (T("To watch TV with you", "உங்களுடன் டிவி பார்க்க", "आपके साथ टीवी देखना"), False)]},
 {"kind": "indirect", "who": T("Selvi", "செல்வி", "सेल्वी"),
  "ctx": T("Selvi sees you looking at her plate of sweets.", "செல்வியின் இனிப்புத் தட்டை நீங்கள் பார்ப்பதை அவள் கவனிக்கிறாள்.", "सेल्वी देखती है कि आप उसकी मिठाई की प्लेट देख रहे हैं।"),
  "line": [T("There's plenty here,", "இங்கே நிறைய இருக்கிறது,", "यहाँ बहुत है,"), T("you know.", "தெரியுமா.", "पता है।")], "cue": [0],
  "q": T("What might Selvi mean?", "செல்வி என்ன சொல்ல வருகிறாள்?", "सेल्वी का क्या मतलब हो सकता है?"),
  "opts": [(T("You are welcome to take some", "நீங்களும் எடுத்துக்கொள்ளலாம்", "आप भी ले सकते हैं"), True), (T("She wants you to stop looking", "பார்ப்பதை நிறுத்தச் சொல்கிறாள்", "वह चाहती है आप देखना बंद करें"), False), (T("She made too many and is upset", "அதிகம் செய்துவிட்டதால் வருத்தம்", "उसने बहुत बना दीं और वह परेशान है"), False)]},
 # ---------------------------------------------------------------- context-dependent
 {"kind": "context", "who": T("an elderly man", "ஒரு முதியவர்", "एक बुज़ुर्ग"),
  "ctx": T("On a crowded bus, an elderly man stands next to your seat, holding the rail.", "நெரிசலான பேருந்தில், ஒரு முதியவர் கம்பியைப் பிடித்தபடி உங்கள் இருக்கை அருகே நிற்கிறார்.", "भरी हुई बस में एक बुज़ुर्ग रेलिंग पकड़कर आपकी सीट के पास खड़े हैं।"),
  "line": [T("My legs", "என் கால்கள்", "आज मेरे पैर"), T("are tired today.", "இன்று சோர்வாக இருக்கின்றன.", "थके हुए हैं।")], "cue": [0, 1],
  "q": T("Here, what might he be hoping for?", "இங்கே, அவர் எதை எதிர்பார்க்கக்கூடும்?", "यहाँ, वे शायद क्या उम्मीद कर रहे हैं?"),
  "opts": [(T("To sit down", "உட்கார", "बैठने की"), True), (T("To see a doctor", "மருத்துவரைப் பார்க்க", "डॉक्टर को दिखाने की"), False), (T("To get off at the next stop", "அடுத்த நிறுத்தத்தில் இறங்க", "अगले स्टॉप पर उतरने की"), False)]},
 {"kind": "context", "who": T("the shopkeeper", "கடைக்காரர்", "दुकानदार"),
  "ctx": T("You give a 500-rupee note for a 20-rupee packet of biscuits.", "20 ரூபாய் பிஸ்கட் பாக்கெட்டுக்கு 500 ரூபாய் நோட்டைக் கொடுக்கிறீர்கள்.", "आप 20 रुपये के बिस्कुट के लिए 500 का नोट देते हैं।"),
  "line": [T("Do you have", "உங்களிடம்", "क्या आपके पास"), T("anything smaller?", "சில்லறை ஏதாவது இருக்கிறதா?", "कुछ छुट्टे हैं?")], "cue": [1],
  "q": T("What does the shopkeeper mean?", "கடைக்காரர் என்ன சொல்கிறார்?", "दुकानदार का क्या मतलब है?"),
  "opts": [(T("He would like a smaller note or coins", "சிறிய நோட்டு அல்லது சில்லறை வேண்டும்", "उन्हें छोटा नोट या सिक्के चाहिए"), True), (T("He wants you to buy a smaller packet", "சிறிய பாக்கெட் வாங்கச் சொல்கிறார்", "वह चाहते हैं आप छोटा पैकेट लें"), False), (T("He thinks the note is fake", "நோட்டு போலி என்று நினைக்கிறார்", "उन्हें लगता है नोट नक़ली है"), False)]},
 {"kind": "context", "who": T("your aunt", "உங்கள் அத்தை", "आपकी मौसी"),
  "ctx": T("You have been visiting your aunt all evening. It is late and she is yawning.", "மாலை முழுவதும் அத்தை வீட்டில் இருக்கிறீர்கள். நேரமாகிவிட்டது, அவர் கொட்டாவி விடுகிறார்.", "आप पूरी शाम मौसी के घर रहे हैं। देर हो गई है और वे जम्हाई ले रही हैं।"),
  "line": [T("Oh, it's already", "ஓ, ஏற்கெனவே", "अरे, अभी से"), T("ten o'clock!", "பத்து மணி ஆகிவிட்டதே!", "दस बज गए!")], "cue": [0, 1],
  "q": T("Here, what might she be hinting?", "இங்கே, அவர் எதைக் குறிப்பிடக்கூடும்?", "यहाँ, वे शायद क्या इशारा कर रही हैं?"),
  "opts": [(T("It may be time for you to go home", "நீங்கள் வீட்டுக்குப் போகும் நேரம்", "शायद आपके घर जाने का समय है"), True), (T("She wants to watch the 10 o'clock news", "10 மணிச் செய்தி பார்க்க வேண்டும்", "वह 10 बजे की ख़बरें देखना चाहती हैं"), False), (T("Her clock is fast", "அவர் கடிகாரம் வேகமாக ஓடுகிறது", "उनकी घड़ी आगे चल रही है"), False)]},
 {"kind": "context", "who": T("the librarian", "நூலகர்", "लाइब्रेरियन"),
  "ctx": T("In the quiet library, your phone has rung twice.", "அமைதியான நூலகத்தில் உங்கள் போன் இருமுறை ஒலித்தது.", "शांत पुस्तकालय में आपका फ़ोन दो बार बज चुका है।"),
  "line": [T("Your phone", "உங்கள் போன்", "आपका फ़ोन"), T("is ringing again.", "மீண்டும் ஒலிக்கிறது.", "फिर से बज रहा है।")], "cue": [1],
  "q": T("Here, what does the librarian want?", "இங்கே, நூலகர் என்ன விரும்புகிறார்?", "यहाँ, लाइब्रेरियन क्या चाहते हैं?"),
  "opts": [(T("For you to silence the phone", "போனை அமைதியாக்க", "आप फ़ोन चुप कर दें"), True), (T("For you to answer it quickly", "விரைவாக எடுக்க", "आप जल्दी फ़ोन उठा लें"), False), (T("To know who is calling", "யார் அழைக்கிறார் என்று அறிய", "जानना कि कौन फ़ोन कर रहा है"), False)]},
 {"kind": "context", "who": T("your friend Arun", "உங்கள் நண்பர் அருண்", "आपका दोस्त अरुण"),
  "ctx": T("You and Arun are leaving a restaurant. It has started to rain. Arun has an umbrella.", "நீங்களும் அருணும் உணவகத்திலிருந்து வெளியே வருகிறீர்கள். மழை தொடங்கிவிட்டது. அருணிடம் குடை உள்ளது.", "आप और अरुण रेस्टोरेंट से निकल रहे हैं। बारिश शुरू हो गई है। अरुण के पास छाता है।"),
  "line": [T("Which way", "நீ எந்தப் பக்கம்", "तुम किस तरफ़"), T("are you going?", "போகிறாய்?", "जा रहे हो?")], "cue": [0, 1],
  "q": T("Here, what might Arun be offering?", "இங்கே, அருண் எதைத் தர முன்வரக்கூடும்?", "यहाँ, अरुण शायद क्या पेशकश कर रहा है?"),
  "opts": [(T("To share his umbrella if you go the same way", "ஒரே வழி என்றால் குடையைப் பகிர", "अगर एक ही रास्ता हो तो छाता साझा करना"), True), (T("To ask you for directions", "உங்களிடம் வழி கேட்க", "आपसे रास्ता पूछना"), False), (T("To say goodbye quickly", "விரைவாக விடைபெற", "जल्दी अलविदा कहना"), False)]},
 # ---------------------------------------------------------------- several plausible meanings
 {"kind": "multiple", "who": T("Priya", "பிரியா", "प्रिया"),
  "ctx": T("You invite Priya to your house for lunch next week.", "அடுத்த வாரம் மதிய உணவுக்கு பிரியாவை வீட்டுக்கு அழைக்கிறீர்கள்.", "आप प्रिया को अगले हफ़्ते दोपहर के खाने पर घर बुलाते हैं।"),
  "line": [T("Maybe", "ஒருவேளை", "शायद"), T("some other time.", "வேறொரு நாள்.", "किसी और दिन।")], "cue": [0, 1],
  "q": T("What could Priya mean? Choose every meaning that is possible.", "பிரியா என்ன சொல்ல வரலாம்? சாத்தியமான எல்லா அர்த்தங்களையும் தேர்ந்தெடுங்கள்.", "प्रिया का क्या मतलब हो सकता है? हर संभव मतलब चुनें।"),
  "opts": [(T("She is busy next week but would like to come later", "அடுத்த வாரம் வேலை, ஆனால் பிறகு வர விரும்புகிறாள்", "अगले हफ़्ते व्यस्त है पर बाद में आना चाहती है"), True), (T("She is politely saying no", "மரியாதையாக மறுக்கிறாள்", "वह शालीनता से मना कर रही है"), True), (T("She wants to come tomorrow instead", "அதற்குப் பதில் நாளையே வர விரும்புகிறாள்", "वह कल ही आना चाहती है"), False)]},
 {"kind": "multiple", "who": T("Vijay", "விஜய்", "विजय"),
  "ctx": T("You show Vijay a shirt you just bought.", "இப்போது வாங்கிய சட்டையை விஜயிடம் காட்டுகிறீர்கள்.", "आप विजय को अभी ख़रीदी कमीज़ दिखाते हैं।"),
  "line": [T("Hmm,", "ம்,", "हम्म,"), T("it's very bright.", "ரொம்பப் பளிச்சென்று இருக்கிறது.", "यह बहुत चटक है।")], "cue": [1],
  "q": T("What could Vijay mean? Choose every meaning that is possible.", "விஜய் என்ன சொல்ல வரலாம்? சாத்தியமான எல்லா அர்த்தங்களையும் தேர்ந்தெடுங்கள்.", "विजय का क्या मतलब हो सकता है? हर संभव मतलब चुनें।"),
  "opts": [(T("He likes how bright it is", "பளிச்சென்று இருப்பது அவனுக்குப் பிடித்திருக்கிறது", "उसे इसका चटकपन पसंद है"), True), (T("He thinks it is too bright for him", "தனக்கு அதிகம் பளிச்சென்று என்று நினைக்கிறான்", "उसे लगता है यह उसके लिए ज़्यादा चटक है"), True), (T("He wants to borrow your shirt", "உங்கள் சட்டையைக் கடன் வாங்க விரும்புகிறான்", "वह आपकी कमीज़ उधार लेना चाहता है"), False)]},
 {"kind": "multiple", "who": T("your sister", "உங்கள் சகோதரி", "आपकी बहन"),
  "ctx": T("You tell your sister you will cook dinner tonight.", "இன்றிரவு நீங்கள் சமைப்பதாகச் சகோதரியிடம் சொல்கிறீர்கள்.", "आप बहन से कहते हैं कि आज रात खाना आप बनाएँगे।"),
  "line": [T("Are you sure?", "நிச்சயமாகவா?", "पक्का?"), T("It's a lot of work.", "நிறைய வேலை இருக்கிறது.", "बहुत काम है।")], "cue": [0, 1],
  "q": T("What could your sister mean? Choose every meaning that is possible.", "உங்கள் சகோதரி என்ன சொல்ல வரலாம்? சாத்தியமான எல்லா அர்த்தங்களையும் தேர்ந்தெடுங்கள்.", "आपकी बहन का क्या मतलब हो सकता है? हर संभव मतलब चुनें।"),
  "opts": [(T("She cares that you might get tired", "நீங்கள் களைத்துவிடுவீர்கள் என்று அக்கறை", "उसे फ़िक्र है कि आप थक जाएँगे"), True), (T("She is offering to help or to do it herself", "உதவவோ தானே செய்யவோ முன்வருகிறாள்", "वह मदद करने या ख़ुद बनाने की पेशकश कर रही है"), True), (T("She is telling you never to cook", "ஒருபோதும் சமைக்க வேண்டாம் என்கிறாள்", "वह कह रही है कि आप कभी खाना न बनाएँ"), False)]},
 {"kind": "multiple", "who": T("your colleague Ganesh", "உங்கள் சக ஊழியர் கணேஷ்", "आपके साथी गणेश"),
  "ctx": T("You ask Ganesh if he liked the lunch you brought for the team.", "குழுவுக்காக நீங்கள் கொண்டு வந்த உணவு பிடித்ததா என்று கணேஷிடம் கேட்கிறீர்கள்.", "आप गणेश से पूछते हैं कि टीम के लिए लाया खाना उन्हें पसंद आया या नहीं।"),
  "line": [T("It was", "அது", "वह"), T("interesting.", "வித்தியாசமாக இருந்தது.", "दिलचस्प था।")], "cue": [1],
  "q": T("What could Ganesh mean? Choose every meaning that is possible.", "கணேஷ் என்ன சொல்ல வரலாம்? சாத்தியமான எல்லா அர்த்தங்களையும் தேர்ந்தெடுங்கள்.", "गणेश का क्या मतलब हो सकता है? हर संभव मतलब चुनें।"),
  "opts": [(T("He liked trying something new", "புதிதாக ஒன்றைச் சுவைத்தது பிடித்திருந்தது", "उन्हें कुछ नया चखना अच्छा लगा"), True), (T("He did not really like it but is being polite", "உண்மையில் பிடிக்கவில்லை, மரியாதைக்காகச் சொல்கிறார்", "उन्हें ख़ास पसंद नहीं आया पर वे शिष्टता दिखा रहे हैं"), True), (T("He wants the recipe right now", "இப்போதே செய்முறை வேண்டும்", "उन्हें अभी रेसिपी चाहिए"), False)]},
]


def L(t):
    return {"en": t[0], "ta": t[1], "hi": t[2]}


out = {"name": {"en": "Everyday conversations", "ta": "அன்றாட உரையாடல்கள்", "hi": "रोज़मर्रा की बातचीत"}, "items": []}
for i, it in enumerate(ITEMS):
    assert all(0 <= c < len(it["line"]) for c in it["cue"]), i
    out["items"].append({"id": "m%02d" % (i + 1), "kind": it["kind"], "who": L(it["who"]), "ctx": L(it["ctx"]),
        "line": [L(c) for c in it["line"]], "cue": it["cue"], "q": L(it["q"]),
        "options": [{"text": L(o[0]), "ok": o[1]} for o in it["opts"]]})
p = pathlib.Path(__file__).resolve().parents[2] / "modules/d7_social/what_they_mean/themes/everyday/theme.json"
p.write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
print("wrote", p, len(out["items"]), "items")
