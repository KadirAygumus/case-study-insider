/** The mock LLM only knows these two requests, so they work without an API key too. */
export const examples = [
  {
    title: 'Forgotten carts in İstanbul',
    request:
      "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
  },
  {
    title: 'An audience that turns out to be empty',
    request: "Son 7 günde sepetine ürün ekleyip alışveriş yapmayan Kilis'teki kullanıcılara SMS ile %20 indirim gönder.",
  },
]
