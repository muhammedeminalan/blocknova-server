// Package apidocs mesajların belgesini tarayıcıda okunacak bir sayfa olarak sunar: /docs.
//
// WebSocket mesajları Swagger ile anlatılamaz; bu işin karşılığı AsyncAPI'dir (asyncapi.com).
// Belge asyncapi.json'dadır, page.html onu AsyncAPI'nin hazır bileşeniyle çizer.
//
// Oyunu, odaları ve bağlantıları bilmez; yalnızca iki sabit dosya verir. Belgenin koddan
// geri kalmasını apidocs_test.go önler: yeni bir mesaj ya da alan belgeye yazılmazsa test kalır.
package apidocs
