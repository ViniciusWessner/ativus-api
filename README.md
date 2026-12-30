<p align="left">
  <img src="https://raw.githubusercontent.com/ViniciusWessner/ativus-api/main/docs/assets/ativus.png" width="120" alt="Ativus">
</p>


# Ativus API

API de gestão de patrimônio empresarial.

A API recebe o cadastro de um patrimônio, publica um evento no RabbitMQ e
um worker processa de forma assíncrona, salvando no MongoDB.

Use e abuse do makefile :)