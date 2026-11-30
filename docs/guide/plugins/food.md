# Food

For a food shop — barotta, kottu, rice and curry, a tea shop. Simple first: buy for the kitchen, sell dishes, and
see from home what the kitchen cost against what the food sold, with no counting every night.

![Food](../../images/plugins/food.jpg)

**Every day — nothing new to learn:**

- **Kitchen items** (flour, oil, eggs, chicken…) are set up once in **Kitchen setup**: they are never offered at the
  till. Anything bought with Kitchen buy becomes one by itself.
- **Kitchen buy** (a till tab): what the cook brings from the Market, **paid in full** from the till, or from any
  supplier **on credit**. It goes straight to the kitchen.
- **Dishes** are a name and a price, sold at the till like anything else.

![Kitchen buy at the till](../../images/plugins/food-buy.jpg)

**The Food page** (**Apps → Food**, `/admin/x/food`): for a week or a month, what was **spent** on the kitchen, the
**food sales**, the **food cost %** and the **profit**, with the trend by period. Finance shows the same money as
"Kitchen costs".

**Count what's left (optional):** at the end of a week or month, count the few dearest things (rice, flour, chicken,
oil…). Food used is then *left before + bought − left after*, so a big stock-up doesn't make one week look bad.
Kitchen setup shows the last count's day.

**Detailed kitchen (a switch, for an owner who wants more):**

- **Recipes** in kitchen units on the **Menu**, and **To the kitchen** for a shop that keeps a store.
- The **recipe check**: what went to the kitchen against what the recipes say the sales used. It only counts a
  period where every dish sold has a recipe.
- **Closing a week** keeps its figures; recipes **learn** from closed weeks, only when the owner taps **Apply**.
- **Swap** one ingredient for another across the Menu (and back).

A shop has this plugin only if it was built with it ([Install & Shop Builder](../install.md)). The
[Demo Room](../demo-room.md)'s **Kottu Corner** is a kottu shop with a year of it.
