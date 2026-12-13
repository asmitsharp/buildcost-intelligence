// Words and numbers shared by the landing page and its search-engine data.

export interface Faq {
  q: { en: string; hi: string };
  a: { en: string; hi: string };
}

export const FAQS: Faq[] = [
  {
    q: { en: "What do I need to upload?", hi: "मुझे क्या अपलोड करना होगा?" },
    a: {
      en: "Your contractor's quote as a PDF or Excel file is enough to check the rates and the maths. If you also add your floor plan, we can check the quantities too, which is where most overcharging hides.",
      hi: "रेट और हिसाब जाँचने के लिए ठेकेदार का कोटेशन (PDF या Excel) काफ़ी है। नक्शा (फ़्लोर प्लान) भी जोड़ें तो हम मात्रा भी जाँच सकते हैं, और ज़्यादातर गड़बड़ी वहीं छिपी होती है।",
    },
  },
  {
    q: { en: "Do you work for contractors or material sellers?", hi: "क्या आप ठेकेदारों या सामग्री बेचने वालों के लिए काम करते हैं?" },
    a: {
      en: "No. We don't sell cement, steel or tiles, we don't pass your details to contractors, and we take no commission from anyone. You pay us once, and the report is written for you.",
      hi: "नहीं। हम सीमेंट, सरिया या टाइल नहीं बेचते, आपकी जानकारी ठेकेदारों को नहीं देते, और किसी से कमीशन नहीं लेते। आप हमें एक बार भुगतान करते हैं और रिपोर्ट आपके लिए बनती है।",
    },
  },
  {
    q: { en: "How long does it take?", hi: "इसमें कितना समय लगता है?" },
    a: {
      en: "After you pay, we read your quote and ask you to answer a few questions about your house and any lines we couldn't read clearly. Your report is made as soon as you answer. If it isn't delivered within 48 hours of paying, you get a full refund.",
      hi: "भुगतान के बाद हम आपका कोटेशन पढ़ते हैं और आपसे घर के बारे में और साफ़ न पढ़ी गई लाइनों के बारे में कुछ सवाल पूछते हैं। जवाब देते ही रिपोर्ट बन जाती है। भुगतान के 48 घंटे में रिपोर्ट न मिले तो पूरा पैसा वापस।",
    },
  },
  {
    q: { en: "How do you know the right rate for my city?", hi: "आपको मेरे शहर का सही रेट कैसे पता?" },
    a: {
      en: "We compare each rate with our rate list for your city, based on your state's public works rates and recent material prices in your city.",
      hi: "हम हर रेट को आपके शहर की हमारी रेट सूची से मिलाते हैं, जो आपके राज्य के सरकारी निर्माण रेट (PWD) और आपके शहर में सामग्री के हाल के भावों पर आधारित है।",
    },
  },
  {
    q: { en: "What if my contractor sends a new quote?", hi: "अगर ठेकेदार नया कोटेशन भेजे तो?" },
    a: {
      en: "You can run the check again once for free within 48 hours of getting your report.",
      hi: "रिपोर्ट मिलने के 48 घंटे के अंदर आप एक बार मुफ़्त में दोबारा जाँच करवा सकते हैं।",
    },
  },
];

// Default prices from the API's billing settings (services/api/internal/billing). The pay screen
// always shows the exact price for the house before anyone pays.
export const SIZE_SLABS = [
  { id: "s1", en: "Up to 1,500 sq ft", hi: "1,500 वर्ग फ़ुट तक" },
  { id: "s2", en: "1,501 to 3,000 sq ft", hi: "1,501 से 3,000 वर्ग फ़ुट" },
  { id: "s3", en: "3,001 to 5,000 sq ft", hi: "3,001 से 5,000 वर्ग फ़ुट" },
  { id: "s4", en: "Above 5,000 sq ft", hi: "5,000 वर्ग फ़ुट से ज़्यादा" },
] as const;

export type SlabId = (typeof SIZE_SLABS)[number]["id"];

export const FILE_SETS = [
  {
    id: "quote",
    en: "Just the quote",
    hi: "सिर्फ़ कोटेशन",
    noteEn: "We check every rate and the maths.",
    noteHi: "हम हर रेट और हिसाब जाँचते हैं।",
    fees: [1299, 1799, 2499],
  },
  {
    id: "plan",
    en: "Quote and floor plan",
    hi: "कोटेशन और नक्शा",
    noteEn: "We also measure the quantities your house needs.",
    noteHi: "हम घर की ज़रूरी मात्रा भी नापते हैं।",
    fees: [2499, 3499, 4999],
  },
  {
    id: "full",
    en: "Quote, floor plan and structure drawing",
    hi: "कोटेशन, नक्शा और स्ट्रक्चर ड्रॉइंग",
    noteEn: "We also check concrete and steel quantities.",
    noteHi: "हम कंक्रीट और सरिये की मात्रा भी जाँचते हैं।",
    fees: [3499, 4999, 6999],
  },
] as const;

export type FileSetId = (typeof FILE_SETS)[number]["id"];

export const ABOVE_5000_PER_SQFT = 1.5;
export const ESTIMATE_FROM = 2999;
