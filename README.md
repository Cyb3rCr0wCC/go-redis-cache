This repository demostrate usage of redis for query caching in golang to achieve optimal performance in real world.

### Before your Begin

We have opted to use the standard library's **`encoding/gob`** package for serializing and deserializing internal Go structs stored in Redis, replacing the use of `encoding/json`.

This decision maximizes application **performance** and **CPU efficiency**. The `encoding/json` package, which relies on text-based encoding and extensive runtime reflection, introduced significant **CPU overhead** during high-volume serialization and deserialization operations. This overhead created a performance **bottleneck** and increased **latency** when interacting with the data store.

By utilizing `gob`'s efficient, Go-native **binary encoding**, we are able to drastically reduce the required CPU cycles for these operations, resulting in:

1. **Lower Latency:** Faster serialization and deserialization times.
2. **Reduced CPU Load:** Freeing up CPU resources for core application logic.
3. **Higher Throughput:** The application can process more Redis requests per second.

Since the data is exclusively read and written by Go services, the cross-language compatibility of JSON is not required, making `gob` the optimal choice for this persistent data caching layer.



### Demo

1. Clone the repo 

``````bash
git clone https://github.com/Cyb3rCr0wCC/go-redis-cache	
``````

2. Run our code

``````bash
go mod tidy
go run main.go
``````

3. Test the code 

When the `api/users` endpoint is accessed for the first time, it retrieves all users from the PostgreSQL database. On subsequent requests, it fetches the users from Redis using the cached key. This means the response from Redis is faster than PostgreSQL, as Redis stores data in memory, whereas PostgreSQL relies on disk storage.

Let's test:

Send request with curl to see response times:

``````bash
curl -s -w "Total Time: %{time_total}s\n" http://192.168.1.102:8080/api/users
``````

Heres result for first request:

![image-20251017101356823](/home/cybercrow/snap/typora/106/.config/Typora/typora-user-images/image-20251017101356823.png)

- Total response time is ***1.25seconds***

And heres the result for second request(from cache):

![image-20251017101449981](/home/cybercrow/snap/typora/106/.config/Typora/typora-user-images/image-20251017101449981.png)

- Total response time is ***0.89seconds***.

Both the database and API are running on our local machine, and due to the low traffic, the response time difference isn't significant. However, in a production environment with heavy traffic, the gap in response times would be much more noticeable.