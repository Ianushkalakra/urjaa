package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

const (
	MINING_DIFFICULTY = 3
	MINING_SENDER     = "Emploee Id"
	MINING_REWARD     = 1.0
)

type Block struct {
	timeStamp    int64
	nonce        int
	previousHash [32]byte
	transactions []*Transaction
}

func NewBlock(nonce int, previousHash [32]byte, transactions []*Transaction) *Block {
	b := new(Block)
	b.timeStamp = time.Now().UnixNano()
	b.nonce = nonce
	b.previousHash = previousHash
	b.transactions = transactions
	return b
}

func (b *Block) Print() {
	fmt.Printf("Nonce	     %d\n", b.nonce)
	fmt.Printf("Timestamp	 %d\n", b.timeStamp)
	fmt.Printf("PreviousHash %x\n", b.previousHash)
	for _, t := range b.transactions {
		t.Print()
	}
}

// for Hashing
func (b *Block) Hash() [32]byte {
	m, _ := json.Marshal(b)
	return sha256.Sum256([]byte(m))
}

func (b *Block) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Timestamp    int64          `json:"timestamp"`
		Nonce        int            `json:"nonce"`
		PreviousHash [32]byte       `json:"previous_hash"`
		transactions []*Transaction `json:"transactions"`
	}{
		Timestamp:    b.timeStamp,
		Nonce:        b.nonce,
		PreviousHash: b.previousHash,
		transactions: b.transactions,
	})
}

// for adding new Blockchain
type Blockchain struct {
	transactionPool   []*Transaction
	chain             []*Block
	blockchainAddress string
}

func NewBlockchain(blockchainAddress string) *Blockchain {
	b := &Block{}
	bc := new(Blockchain)
	bc.blockchainAddress = blockchainAddress
	bc.CreateBlock(0, b.Hash())
	return bc
}
func (bc *Blockchain) CreateBlock(nonce int, previoushash [32]byte) *Block {
	b := NewBlock(nonce, previoushash, bc.transactionPool)
	bc.chain = append(bc.chain, b)
	bc.transactionPool = []*Transaction{}
	return b
}
func (bc *Blockchain) LastBlock() *Block {
	return bc.chain[len(bc.chain)-1]
}

func (bc *Blockchain) Print() {
	for i, block := range bc.chain {
		fmt.Printf("\n%s Chain %d %s\n", strings.Repeat("-", 25), i, strings.Repeat("-", 25))
		block.Print()
	}
	fmt.Printf("%s\n", strings.Repeat("*", 50))
}

func (bc *Blockchain) AddTransaction(sender string, recipient string, value float32) {
	t := NewTransaction(sender, recipient, value)
	bc.transactionPool = append(bc.transactionPool, t)
}

func (bc *Blockchain) AddTransaction1(sender string, recipient string, value float32) {
	t := NewTransaction(sender, recipient, value)
	bc.transactionPool = append(bc.transactionPool, t)
}

//part for nonce

func (bc *Blockchain) CopyTransactionPool() []*Transaction {
	transactions := make([]*Transaction, 0)
	for _, t := range bc.transactionPool {
		transactions = append(transactions,
			NewTransaction(t.senderBlockchainAddress,
				t.recipentBlockchainAddress,
				t.value))
	}
	return transactions
}

func (bc *Blockchain) ValidProof(nonce int, previousHash [32]byte, transactions []*Transaction, difficulty int) bool {
	zeros := strings.Repeat("0", difficulty)
	guessBlock := Block{0, nonce, previousHash, transactions}
	guessHashStr := fmt.Sprintf("%x", guessBlock.Hash())
	return guessHashStr[:difficulty] == zeros
}

func (bc *Blockchain) ProofOfWork() int {
	transactions := bc.CopyTransactionPool()
	previousHash := bc.LastBlock().Hash()
	nonce := 0
	for !bc.ValidProof(nonce, previousHash, transactions, MINING_DIFFICULTY) {
		nonce += 1
	}
	return nonce
}

// for Mining
func (bc *Blockchain) Mining() bool {
	// Add the mining reward transaction
	//bc.AddTransaction1(MINING_SENDER, bc.blockchainAddress, MINING_REWARD)

	// Perform proof of work
	nonce := bc.ProofOfWork()
	previousHash := bc.LastBlock().Hash()

	// Create a new block
	bc.CreateBlock(nonce, previousHash)

	// Print mining details for the newly mined block
	fmt.Printf("Miner:    %s\n", bc.blockchainAddress)
	fmt.Printf("Address:  %s\n", MINING_SENDER)
	fmt.Printf("Value:    %f Credit\n", MINING_REWARD)

	log.Println("action=mining, status=success")
	return true
}

func (bc *Blockchain) CalculateTotalAmount(blockchainAddress string) float32 {
	var totalAmount float32 = 0.0
	for _, b := range bc.chain {
		for _, t := range b.transactions {
			value := t.value
			if blockchainAddress == t.recipentBlockchainAddress {
				totalAmount = +value
			}
			if blockchainAddress == t.senderBlockchainAddress {
				totalAmount = -value
			}
		}
	}
	return totalAmount
}

//part for transaction pool

type Transaction struct {
	senderBlockchainAddress   string
	recipentBlockchainAddress string
	value                     float32
}

func NewTransaction(sender string, recipient string, value float32) *Transaction {
	return &Transaction{sender, recipient, value}
}
func (t *Transaction) Print() {
	fmt.Printf("%s\n", strings.Repeat("..", 50))
	fmt.Printf("Sender   	%s\n", t.senderBlockchainAddress)
	fmt.Printf("Reciever 	%s\n", t.recipentBlockchainAddress)
	fmt.Printf("value    	%f Kilo Watt\n", t.value)
}

// Update the MiningPrint function in the Transaction struct
// func (t *Transaction) MiningPrint(miner string, value float64) {
// 	fmt.Printf("%s\n", strings.Repeat("..", 50))
// 	fmt.Printf("Miner:    %s\n", miner)
// 	fmt.Printf("Address:  %s\n", MINING_SENDER)
// 	fmt.Printf("Value:    %f Crypto\n", value)
// }

func (t *Transaction) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Sender    string  `json:"Sender"`
		Recipient string  `json:"Reciever"`
		Value     float32 `json:"value"`
	}{
		Sender:    t.senderBlockchainAddress,
		Recipient: t.recipentBlockchainAddress,
		Value:     t.value,
	})
}

func init() {
	log.SetPrefix("Blockchain: ")
	r := mux.NewRouter()
	r.HandleFunc("/", homeHandler).Methods("GET")
	r.HandleFunc("/{page}", pageHandler).Methods("GET")
	http.Handle("/", r)
}
func homeHandler(w http.ResponseWriter, r *http.Request) {
	err := template.Must(template.ParseFiles("template/login.html")).Execute(w, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func pageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	page := vars["page"]

	err := template.Must(template.ParseFiles("template/"+page+".html")).Execute(w, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func main() {
	http.ListenAndServe(":8000", nil)
	// block := &Block{nonce: 1}
	// fmt.Printf("%x\n", block.Hash())
	myBlockchainAddress := "Urjalink official Validator"
	blockChain := NewBlockchain(myBlockchainAddress)
	blockChain.Print()

	blockChain.AddTransaction("Chandigarh University", "Punjab State Government", 8.0)
	blockChain.Mining()
	blockChain.Print()

	blockChain.AddTransaction("VIT Bhopal", "Madhya Pradesh State Government", 5.0)
	blockChain.Mining()
	blockChain.Print()

	fmt.Printf("\nPunjab State Government totally recived %.1f kilo watt\n", blockChain.CalculateTotalAmount("Punjab State Government"))
	fmt.Printf("\nMadhya Pradesh State Government totally recived %.1f kilo watt\n", blockChain.CalculateTotalAmount("Madhya Pradesh State Government"))
	fmt.Printf("\nChandigarh University totally supplied %.1f kilo watt\n", -1*blockChain.CalculateTotalAmount("Chandigarh University"))
	fmt.Printf("\nVIT Bhopal totally supplied %.1f kilo watt\n", -1*blockChain.CalculateTotalAmount("VIT Bhopal"))
}

/* Output--


------------------------- Chain 0 -------------------------
Nonce        0
Timestamp        1695760894161837900
PreviousHash 5d15c5b94dad8ea8e68a3306804a279cb66a83f66ee8dac78931c20a36f4ae47
**************************************************
Miner:    Urjalink official Validator
Address:  Emploee Id
Value:    1.000000 Credit
Blockchain: 2023/09/27 02:11:34 action=mining, status=success

------------------------- Chain 0 -------------------------
Nonce        0
Timestamp        1695760894161837900
PreviousHash 5d15c5b94dad8ea8e68a3306804a279cb66a83f66ee8dac78931c20a36f4ae47

------------------------- Chain 1 -------------------------
Nonce        3945
Timestamp        1695760894184812600
PreviousHash 10c282de5cd54d11ecc2f8ef2cfb74e33f47dcbb6d200ac4c15a54c0afc6de5a
....................................................................................................
Sender          Chandigarh University
Reciever        Punjab State Government
value           8.000000 Kilo Watt
**************************************************
Miner:    Urjalink official Validator
Address:  Emploee Id
Value:    1.000000 Credit
Blockchain: 2023/09/27 02:11:34 action=mining, status=success

------------------------- Chain 0 -------------------------
Nonce        0
Timestamp        1695760894161837900
PreviousHash 5d15c5b94dad8ea8e68a3306804a279cb66a83f66ee8dac78931c20a36f4ae47

------------------------- Chain 1 -------------------------
Nonce        3945
Timestamp        1695760894184812600
PreviousHash 10c282de5cd54d11ecc2f8ef2cfb74e33f47dcbb6d200ac4c15a54c0afc6de5a
....................................................................................................
Sender          Chandigarh University
Reciever        Punjab State Government
value           8.000000 Kilo Watt

------------------------- Chain 2 -------------------------
Nonce        3432
Timestamp        1695760894215432500
PreviousHash 05b97ff9a115302c4321bfdf3b8457ee498c60fd3073fc1832a6f37ba70e3f77
....................................................................................................
Sender          VIT Bhopal
Reciever        Madhya Pradesh State Government
value           5.000000 Kilo Watt
**************************************************



Punjab State Government totally recived 8.0 kilo watt

Madhya Pradesh State Government totally recived 5.0 kilo watt

Chandigarh University totally supplied 8.0 kilo watt

VIT Bhopal totally supplied 5.0 kilo watt



*/
