/*
  Part of exercise file for Learning Golang
*/

const express = require("express");
const app = express();
const port = 8000;

app.use(express.json());
app.use(express.urlencoded({ extended: true }));

app.get("/", (req, res) => {
  res.status(200).send("Welcome to Learning Golang server");
});

app.get("/get", (req, res) => {
  res.status(200).json({ message: "Hello from Learning Golang" });
});

app.post("/post", (req, res) => {
  let myJson = req.body; // your JSON

  res.status(200).send(myJson);
});

app.post("/postform", (req, res) => {
  res.status(200).send(JSON.stringify(req.body));
});

app.listen(port, () => {
  console.log(`Server is listening at http://localhost:${port}`);
});
