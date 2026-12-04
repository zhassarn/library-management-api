package docs

const OpenAPISpec = `{
  "openapi": "3.0.3",
  "info": {
    "title": "Library Management API",
    "version": "2.0.0",
    "description": "Кітапхананы басқаруға арналған REST API (Go, net/http, PostgreSQL, JWT). Алдымен POST /api/auth/login арқылы токен алып, жоғарыдағы Authorize батырмасына енгізіңіз. Әкімші: admin@library.kz / Admin123!"
  },
  "servers": [
    {
      "url": "http://localhost:8080"
    }
  ],
  "tags": [
    {
      "name": "Health",
      "description": "Жұмыс қабілеті"
    },
    {
      "name": "Auth",
      "description": "Тіркелу және аутентификация"
    },
    {
      "name": "Books",
      "description": "Кітаптар"
    },
    {
      "name": "Readers",
      "description": "Оқырмандар"
    },
    {
      "name": "Loans",
      "description": "Кітап беру және қайтару"
    },
    {
      "name": "Statistics",
      "description": "Статистика"
    }
  ],
  "paths": {
    "/api/health": {
      "get": {
        "tags": [
          "Health"
        ],
        "summary": "Сервердің жұмыс қабілетін тексеру",
        "security": [],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "type": "object",
                      "properties": {
                        "status": {
                          "type": "string",
                          "example": "UP"
                        },
                        "time": {
                          "type": "string"
                        },
                        "uptimeSeconds": {
                          "type": "integer"
                        }
                      }
                    }
                  }
                }
              }
            }
          }
        }
      }
    },
    "/api/health/db": {
      "get": {
        "tags": [
          "Health"
        ],
        "summary": "PostgreSQL қосылымын тексеру",
        "security": [],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "type": "object",
                      "properties": {
                        "database": {
                          "type": "string",
                          "example": "UP"
                        }
                      }
                    }
                  }
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        }
      }
    },
    "/api/auth/register": {
      "post": {
        "tags": [
          "Auth"
        ],
        "summary": "Пайдаланушыны тіркеу (USER рөлі)",
        "security": [],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/RegisterInput"
              },
              "example": {
                "username": "aruzhan",
                "email": "aruzhan@mail.kz",
                "password": "Secret123"
              }
            }
          }
        },
        "responses": {
          "201": {
            "description": "Құрылды",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/User"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "409": {
            "description": "Бизнес-ереже бұзылды",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        }
      }
    },
    "/api/auth/login": {
      "post": {
        "tags": [
          "Auth"
        ],
        "summary": "Кіру және JWT алу",
        "security": [],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/LoginInput"
              },
              "example": {
                "email": "admin@library.kz",
                "password": "Admin123!"
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/LoginResult"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Email немесе құпиясөз қате",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        }
      }
    },
    "/api/auth/me": {
      "get": {
        "tags": [
          "Auth"
        ],
        "summary": "Ағымдағы пайдаланушы",
        "description": "Рұқсат: USER, ADMIN",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/User"
                    }
                  }
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        }
      }
    },
    "/api/books": {
      "get": {
        "tags": [
          "Books"
        ],
        "summary": "Барлық кітаптар",
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "type": "array",
                      "items": {
                        "$ref": "#/components/schemas/Book"
                      }
                    }
                  }
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: USER, ADMIN"
      },
      "post": {
        "tags": [
          "Books"
        ],
        "summary": "Кітап қосу",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/BookInput"
              },
              "example": {
                "title": "Learning Go",
                "author": "Jon Bodner",
                "year": 2021,
                "genre": "IT",
                "totalCopies": 2
              }
            }
          }
        },
        "responses": {
          "201": {
            "description": "Құрылды",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Book"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    },
    "/api/books/search": {
      "get": {
        "tags": [
          "Books"
        ],
        "summary": "Кітаптарды сүзу",
        "parameters": [
          {
            "name": "title",
            "in": "query",
            "required": false,
            "schema": {
              "type": "string"
            },
            "description": "Атауы бойынша"
          },
          {
            "name": "author",
            "in": "query",
            "required": false,
            "schema": {
              "type": "string"
            },
            "description": "Автор бойынша",
            "example": "Martin"
          },
          {
            "name": "genre",
            "in": "query",
            "required": false,
            "schema": {
              "type": "string"
            },
            "description": "Жанр бойынша",
            "example": "IT"
          },
          {
            "name": "year",
            "in": "query",
            "required": false,
            "schema": {
              "type": "integer"
            },
            "description": "Шыққан жылы"
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "type": "array",
                      "items": {
                        "$ref": "#/components/schemas/Book"
                      }
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: USER, ADMIN"
      }
    },
    "/api/books/{id}": {
      "get": {
        "tags": [
          "Books"
        ],
        "summary": "Кітапты ID бойынша алу",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "integer",
              "minimum": 1
            },
            "example": 1
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Book"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: USER, ADMIN"
      },
      "put": {
        "tags": [
          "Books"
        ],
        "summary": "Кітапты жаңарту",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "integer",
              "minimum": 1
            },
            "example": 1
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/BookInput"
              },
              "example": {
                "title": "Learning Go, 2nd Edition",
                "author": "Jon Bodner",
                "year": 2024,
                "genre": "IT",
                "totalCopies": 3
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Book"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "409": {
            "description": "Бизнес-ереже бұзылды",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      },
      "delete": {
        "tags": [
          "Books"
        ],
        "summary": "Кітапты жою",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "integer",
              "minimum": 1
            },
            "example": 1
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Deleted"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "409": {
            "description": "Бизнес-ереже бұзылды",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    },
    "/api/readers": {
      "get": {
        "tags": [
          "Readers"
        ],
        "summary": "Барлық оқырмандар (аты бойынша іздеу)",
        "parameters": [
          {
            "name": "name",
            "in": "query",
            "required": false,
            "schema": {
              "type": "string"
            },
            "description": "Аты немесе тегі бойынша іздеу"
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "type": "array",
                      "items": {
                        "$ref": "#/components/schemas/Reader"
                      }
                    }
                  }
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      },
      "post": {
        "tags": [
          "Readers"
        ],
        "summary": "Оқырманды тіркеу",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/ReaderInput"
              },
              "example": {
                "firstName": "Дана",
                "lastName": "Әбілқызы",
                "email": "dana@mail.kz",
                "age": 19
              }
            }
          }
        },
        "responses": {
          "201": {
            "description": "Құрылды",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Reader"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "409": {
            "description": "Бизнес-ереже бұзылды",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    },
    "/api/readers/{id}": {
      "get": {
        "tags": [
          "Readers"
        ],
        "summary": "Оқырманды алу",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "integer",
              "minimum": 1
            },
            "example": 1
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Reader"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      },
      "put": {
        "tags": [
          "Readers"
        ],
        "summary": "Оқырманды жаңарту",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "integer",
              "minimum": 1
            },
            "example": 1
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/ReaderInput"
              },
              "example": {
                "firstName": "Дана",
                "lastName": "Әбілқызы",
                "email": "dana@mail.kz",
                "age": 19,
                "isActive": true
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Reader"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "409": {
            "description": "Бизнес-ереже бұзылды",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      },
      "delete": {
        "tags": [
          "Readers"
        ],
        "summary": "Оқырманды жою",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "integer",
              "minimum": 1
            },
            "example": 1
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Deleted"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "409": {
            "description": "Бизнес-ереже бұзылды",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    },
    "/api/readers/{id}/loans": {
      "get": {
        "tags": [
          "Readers"
        ],
        "summary": "Оқырманның берілім тарихы",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "integer",
              "minimum": 1
            },
            "example": 1
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "type": "array",
                      "items": {
                        "$ref": "#/components/schemas/Loan"
                      }
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    },
    "/api/loans": {
      "get": {
        "tags": [
          "Loans"
        ],
        "summary": "Барлық берілімдер",
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "type": "array",
                      "items": {
                        "$ref": "#/components/schemas/Loan"
                      }
                    }
                  }
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      },
      "post": {
        "tags": [
          "Loans"
        ],
        "summary": "Кітап беру",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/LoanInput"
              },
              "example": {
                "bookId": 5,
                "readerId": 4,
                "days": 14
              }
            }
          }
        },
        "responses": {
          "201": {
            "description": "Құрылды",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Loan"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "409": {
            "description": "Бизнес-ереже бұзылды",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    },
    "/api/loans/active": {
      "get": {
        "tags": [
          "Loans"
        ],
        "summary": "Белсенді берілімдер",
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "type": "array",
                      "items": {
                        "$ref": "#/components/schemas/Loan"
                      }
                    }
                  }
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    },
    "/api/loans/{id}": {
      "get": {
        "tags": [
          "Loans"
        ],
        "summary": "Берілімді алу",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "integer",
              "minimum": 1
            },
            "example": 1
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Loan"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    },
    "/api/loans/{id}/return": {
      "put": {
        "tags": [
          "Loans"
        ],
        "summary": "Кітапты қайтару",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "integer",
              "minimum": 1
            },
            "example": 1
          }
        ],
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Loan"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Қате деректер / қате JSON",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "404": {
            "description": "Ресурс табылмады",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "409": {
            "description": "Бизнес-ереже бұзылды",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    },
    "/api/statistics": {
      "get": {
        "tags": [
          "Statistics"
        ],
        "summary": "Кітапхана статистикасы",
        "responses": {
          "200": {
            "description": "Сәтті",
            "content": {
              "application/json": {
                "schema": {
                  "allOf": [
                    {
                      "$ref": "#/components/schemas/ApiResponse"
                    }
                  ],
                  "properties": {
                    "result": {
                      "$ref": "#/components/schemas/Statistics"
                    }
                  }
                }
              }
            }
          },
          "401": {
            "description": "Токен жоқ, жарамсыз немесе мерзімі өткен",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 401,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "TOKEN_MISSING",
                  "errorMessage": "Авторизация токені жоқ"
                }
              }
            }
          },
          "403": {
            "description": "Рөл жеткіліксіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 403,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "FORBIDDEN",
                  "errorMessage": "Бұл әрекетке рұқсат жоқ: USER рөлі жеткіліксіз"
                }
              }
            }
          },
          "503": {
            "description": "Дерекқор уақытша қолжетімсіз",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/ErrorResponse"
                },
                "example": {
                  "statusCode": 503,
                  "isSuccess": false,
                  "result": null,
                  "errorCode": "DB_UNAVAILABLE",
                  "errorMessage": "Дерекқор уақытша қолжетімсіз"
                }
              }
            }
          }
        },
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "description": "Рұқсат: ADMIN"
      }
    }
  },
  "components": {
    "schemas": {
      "ApiResponse": {
        "type": "object",
        "properties": {
          "statusCode": {
            "type": "integer",
            "example": 200
          },
          "isSuccess": {
            "type": "boolean",
            "example": true
          },
          "result": {},
          "errorCode": {
            "type": "string",
            "nullable": true,
            "example": null
          },
          "errorMessage": {
            "type": "string",
            "nullable": true,
            "example": null
          }
        }
      },
      "ErrorResponse": {
        "type": "object",
        "properties": {
          "statusCode": {
            "type": "integer",
            "example": 409
          },
          "isSuccess": {
            "type": "boolean",
            "example": false
          },
          "result": {
            "nullable": true,
            "example": null
          },
          "errorCode": {
            "type": "string",
            "example": "BOOK_NOT_AVAILABLE"
          },
          "errorMessage": {
            "type": "string",
            "example": "Кітаптың қолжетімді даналары жоқ"
          }
        }
      },
      "Book": {
        "type": "object",
        "properties": {
          "id": {
            "type": "integer"
          },
          "title": {
            "type": "string"
          },
          "author": {
            "type": "string"
          },
          "year": {
            "type": "integer"
          },
          "genre": {
            "type": "string"
          },
          "totalCopies": {
            "type": "integer"
          },
          "availableCopies": {
            "type": "integer"
          }
        }
      },
      "BookInput": {
        "type": "object",
        "required": [
          "title",
          "author",
          "year",
          "genre",
          "totalCopies"
        ],
        "properties": {
          "title": {
            "type": "string"
          },
          "author": {
            "type": "string"
          },
          "year": {
            "type": "integer",
            "minimum": 1450
          },
          "genre": {
            "type": "string"
          },
          "totalCopies": {
            "type": "integer",
            "minimum": 1,
            "maximum": 1000
          }
        }
      },
      "Reader": {
        "type": "object",
        "properties": {
          "id": {
            "type": "integer"
          },
          "firstName": {
            "type": "string"
          },
          "lastName": {
            "type": "string"
          },
          "email": {
            "type": "string"
          },
          "age": {
            "type": "integer"
          },
          "isActive": {
            "type": "boolean"
          }
        }
      },
      "ReaderInput": {
        "type": "object",
        "required": [
          "firstName",
          "lastName",
          "email",
          "age"
        ],
        "properties": {
          "firstName": {
            "type": "string"
          },
          "lastName": {
            "type": "string"
          },
          "email": {
            "type": "string",
            "format": "email"
          },
          "age": {
            "type": "integer",
            "minimum": 6,
            "maximum": 120
          },
          "isActive": {
            "type": "boolean",
            "default": true
          }
        }
      },
      "Loan": {
        "type": "object",
        "properties": {
          "id": {
            "type": "integer"
          },
          "bookId": {
            "type": "integer"
          },
          "readerId": {
            "type": "integer"
          },
          "borrowedAt": {
            "type": "string",
            "format": "date-time"
          },
          "dueDate": {
            "type": "string",
            "format": "date-time"
          },
          "returnedAt": {
            "type": "string",
            "format": "date-time",
            "nullable": true
          },
          "isReturned": {
            "type": "boolean"
          }
        }
      },
      "LoanInput": {
        "type": "object",
        "required": [
          "bookId",
          "readerId"
        ],
        "properties": {
          "bookId": {
            "type": "integer"
          },
          "readerId": {
            "type": "integer"
          },
          "days": {
            "type": "integer",
            "minimum": 1,
            "maximum": 60,
            "default": 14
          }
        }
      },
      "Deleted": {
        "type": "object",
        "properties": {
          "deletedId": {
            "type": "integer"
          }
        }
      },
      "TopBook": {
        "type": "object",
        "properties": {
          "bookId": {
            "type": "integer"
          },
          "title": {
            "type": "string"
          },
          "loanCount": {
            "type": "integer"
          }
        }
      },
      "MonthStat": {
        "type": "object",
        "properties": {
          "month": {
            "type": "string"
          },
          "count": {
            "type": "integer"
          }
        }
      },
      "Statistics": {
        "type": "object",
        "properties": {
          "totalBooks": {
            "type": "integer"
          },
          "totalCopies": {
            "type": "integer"
          },
          "availableCopies": {
            "type": "integer"
          },
          "availabilityPercent": {
            "type": "number"
          },
          "totalReaders": {
            "type": "integer"
          },
          "activeReaders": {
            "type": "integer"
          },
          "totalLoans": {
            "type": "integer"
          },
          "activeLoans": {
            "type": "integer"
          },
          "overdueLoans": {
            "type": "integer"
          },
          "topBooks": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TopBook"
            }
          },
          "loansByMonth": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/MonthStat"
            }
          }
        }
      },
      "User": {
        "type": "object",
        "properties": {
          "id": {
            "type": "integer"
          },
          "username": {
            "type": "string"
          },
          "email": {
            "type": "string"
          },
          "role": {
            "type": "string",
            "enum": [
              "USER",
              "ADMIN"
            ]
          },
          "createdAt": {
            "type": "string",
            "format": "date-time"
          }
        }
      },
      "RegisterInput": {
        "type": "object",
        "required": [
          "username",
          "email",
          "password"
        ],
        "properties": {
          "username": {
            "type": "string",
            "minLength": 3,
            "maxLength": 50
          },
          "email": {
            "type": "string",
            "format": "email"
          },
          "password": {
            "type": "string",
            "format": "password",
            "minLength": 8
          }
        }
      },
      "LoginInput": {
        "type": "object",
        "required": [
          "password"
        ],
        "properties": {
          "email": {
            "type": "string"
          },
          "username": {
            "type": "string"
          },
          "password": {
            "type": "string",
            "format": "password"
          }
        }
      },
      "LoginResult": {
        "type": "object",
        "properties": {
          "token": {
            "type": "string"
          },
          "tokenType": {
            "type": "string",
            "example": "Bearer"
          },
          "expiresAt": {
            "type": "string",
            "format": "date-time"
          },
          "user": {
            "$ref": "#/components/schemas/User"
          }
        }
      }
    },
    "securitySchemes": {
      "bearerAuth": {
        "type": "http",
        "scheme": "bearer",
        "bearerFormat": "JWT",
        "description": "POST /api/auth/login арқылы алынған токен"
      }
    }
  }
}`
