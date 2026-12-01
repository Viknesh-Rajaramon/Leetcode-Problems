package main

type Cashier struct {
	n        int
	discount float64
	count    int
	price    map[int]int
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
	price := make(map[int]int)
	for i := range len(products) {
		price[products[i]] = prices[i]
	}

	return Cashier{
		n:        n,
		discount: float64(discount),
		count:    0,
		price:    price,
	}
}

func (this *Cashier) GetBill(product []int, amount []int) float64 {
	this.count++
	bill := 0.0
	for i := range len(product) {
		bill += float64(this.price[product[i]] * amount[i])
	}

	if this.count == this.n {
		this.count = 0
		bill -= bill * this.discount / 100
	}

	return bill
}

/**
 * Your Cashier object will be instantiated and called as such:
 * obj := Constructor(n, discount, products, prices);
 * param_1 := obj.GetBill(product,amount);
 */
