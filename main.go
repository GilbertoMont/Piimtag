package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	ha "Vet-Unificado/Vet/Handlers"
	setup "Vet-Unificado/Vet/Setup"
	stripe "Vet-Unificado/Vet/Stripe"
	utils "Vet-Unificado/Vet/Utils"
	bd "Vet-Unificado/Vet/baseDeDatos"
	email "Vet-Unificado/Vet/emailServices"
	bdf "Vet-Unificado/gin-vet-front/BaseDeDatos"
	user "Vet-Unificado/gin-vet-front/Usuarios"
	mas "Vet-Unificado/gin-vet-front/mascotas"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := setup.Setup(); err != nil {
		panic("Error al configurar la aplicación: " + err.Error())
	}

	setup.ConectarBD()

	router := gin.Default()

	config := cors.Config{
		AllowOrigins:     []string{"*"},                                       // Permite todos los orígenes, puedes cambiar "*" por URLs específicas si es necesario
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}, // Métodos permitidos
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"}, // Encabezados permitidos
		ExposeHeaders:    []string{"Content-Length"},                          // Encabezados expuestos
		AllowCredentials: true,                                                // Permitir credenciales
	}

	// Configurar las sesiones
	store := cookie.NewStore([]byte("secret"))
	store.Options(sessions.Options{
		// No es necesario configurar Secure en HTTP
		HttpOnly: true,     // Evita el acceso a la cookie mediante JavaScript
		MaxAge:   4 * 3600, // Duración de la sesión en segundos
		Path:     "/",      // Ruta para la cual la cookie es válida
	})
	router.Use(sessions.Sessions("mysession", store))
	router.Use(cors.New(config))

	// Rutas para servir archivos estáticos de librerias de JS, CSS etc  y plantillas
	router.Static("/css", "./css")
	router.Static("/img", "./img")
	router.Static("/images", "./images")
	router.Static("/js", "./js")
	router.Static("/vendor", "./vendor")
	router.Static("/fonts", "./fonts")
	router.Static("/pdfs", "./pdfs")
	router.Static("/Local", "./Local")

	router.Static("/assets-pets", "./assets-pets")
	router.Static("/assets", "./assets")

	router.LoadHTMLGlob("templates/*.html")

	// Manejar errores 404
	router.NoRoute(HandleNotFound)

	// Rutas
	router.GET("/Suscripciones-vigencia", bd.ActualizarEstadoVeterinariasHandler)
	router.GET("/", showLandingHome)
	router.GET("/checkout", showCheckoutHome)
	router.GET("/home2", showLandingHome2)
	router.GET("/login", showLoginPage)
	router.GET("/messages", showMessagesPage)
	router.GET("/reset-password", showResetPasswordPage)
	router.POST("/login", RedirectIfAuthenticated(), bdf.PerformLogin)
	router.GET("/home", AuthRequired("Cliente"), user.ShowUserAndPetList)
	router.GET("/Vet-home", AuthRequired("Veterinario", "Veterinaria"), showVetHomePage)
	router.GET("/superusuario-home", AuthRequired("SuperUsuario"), showSuperUserHome)
	router.GET("/Vet-Profile", AuthRequired("Veterinario", "Veterinaria"), user.ShowVetProfile)
	router.GET("/User-Profile", AuthRequired("Cliente"), user.ShowUserProfile)
	router.GET("/Superuser-Profile", AuthRequired("SuperUsuario"), user.ShowSuperuserProfile)
	router.GET("/register", showRegisterPage)
	router.POST("/register", bdf.HandleRegister)
	router.GET("/register-Vet", showRegisterVetPage)
	router.GET("/register-SuperUsuario", AuthRequired(), showSuperUserRegisterPage)
	router.POST("/register-SuperUsuario", AuthRequired(), bdf.HandleSuperUserRegister)
	router.GET("/register-Veterinario", AuthRequired(), showVetRegisterPage)
	router.GET("/register-Date", AuthRequired(), showVetRegisterDate)
	router.GET("/Tag-Sell", AuthRequired(), showTagSell)
	router.GET("/Date-List", AuthRequired(), showVetDateList)
	router.GET("/Cliente-Date-List", AuthRequired(), showClientDateList)
	router.GET("/Client-List", AuthRequired(), showVetClientList)
	router.GET("/fetch-usernames", bdf.FetchUsernames)
	router.GET("/cita-details-:id", bd.CitaDetalles)
	router.GET("/success/:orderType/:randomCode/:email", stripe.HandleRedirectToSuccessPage)
	router.GET("/cancel", cancelHandler)
	router.POST("/Ventas-Placa", stripe.HandleCheckoutPrueba)
	router.POST("/Ventas-Reposición", stripe.HandleCheckoutReposicion)
	router.POST("/Ventas-Suscripcion-3", stripe.HandleCheckoutSuscripcion3)
	router.POST("/Ventas-Suscripcion-6", stripe.HandleCheckoutSuscripcion6)
	router.POST("/Ventas-Suscripcion-1", stripe.HandleCheckoutSuscripcion1)
	router.GET("/user-list", func(c *gin.Context) {
		session := sessions.Default(c)
		username := session.Get("nombre")
		email := session.Get("email")
		municipio := session.Get("municipio")
		estado := session.Get("estado")

		lastActivity := session.Get("last_activity")
		if lastActivity != nil {
			if ts, ok := lastActivity.(int64); ok {
				lastTime := time.Unix(ts, 0)
				if time.Since(lastTime) > 4*time.Hour {
					session.Clear()
					session.Save()
					c.Redirect(http.StatusFound, "/login")
					fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
					return
				}
			} else {
				fmt.Println("Error: last_activity no es un int64 válido")
			}
		}

		// Actualizar la hora de la última actividad
		session.Set("last_activity", time.Now())
		session.Save()

		c.HTML(http.StatusOK, "superuserUsersList.html", gin.H{
			"username":  username,
			"email":     email,
			"municipio": municipio,
			"estado":    estado,
		})
	})
	router.GET("/Superuser-list", func(c *gin.Context) {
		session := sessions.Default(c)
		username := session.Get("nombre")
		email := session.Get("email")
		municipio := session.Get("municipio")
		estado := session.Get("estado")

		lastActivity := session.Get("last_activity")
		if lastActivity != nil {
			if ts, ok := lastActivity.(int64); ok {
				lastTime := time.Unix(ts, 0)
				if time.Since(lastTime) > 4*time.Hour {
					session.Clear()
					session.Save()
					c.Redirect(http.StatusFound, "/login")
					fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
					return
				}
			} else {
				fmt.Println("Error: last_activity no es un int64 válido")
			}
		}

		// Actualizar la hora de la última actividad
		session.Set("last_activity", time.Now())
		session.Save()
		c.HTML(http.StatusOK, "superusersList.html", gin.H{
			"username":  username,
			"email":     email,
			"municipio": municipio,
			"estado":    estado,
		})
	})
	router.GET("/MedVets-list", func(c *gin.Context) {
		session := sessions.Default(c)
		username := session.Get("nombre")
		email := session.Get("email")
		municipio := session.Get("municipio")
		estado := session.Get("estado")

		lastActivity := session.Get("last_activity")
		if lastActivity != nil {
			if ts, ok := lastActivity.(int64); ok {
				lastTime := time.Unix(ts, 0)
				if time.Since(lastTime) > 4*time.Hour {
					session.Clear()
					session.Save()
					c.Redirect(http.StatusFound, "/login")
					fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
					return
				}
			} else {
				fmt.Println("Error: last_activity no es un int64 válido")
			}
		}

		// Actualizar la hora de la última actividad
		session.Set("last_activity", time.Now())
		session.Save()

		c.HTML(http.StatusOK, "superuserMedList.html", gin.H{
			"username":  username,
			"email":     email,
			"municipio": municipio,
			"estado":    estado,
		})
	})
	router.GET("/Dist-list", func(c *gin.Context) {
		session := sessions.Default(c)
		username := session.Get("nombre")
		email := session.Get("email")
		municipio := session.Get("municipio")
		estado := session.Get("estado")

		lastActivity := session.Get("last_activity")
		if lastActivity != nil {
			if ts, ok := lastActivity.(int64); ok {
				lastTime := time.Unix(ts, 0)
				if time.Since(lastTime) > 4*time.Hour {
					session.Clear()
					session.Save()
					c.Redirect(http.StatusFound, "/login")
					fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
					return
				}
			} else {
				fmt.Println("Error: last_activity no es un int64 válido")
			}
		}

		// Actualizar la hora de la última actividad
		session.Set("last_activity", time.Now())
		session.Save()

		c.HTML(http.StatusOK, "superuserDistList.html", gin.H{
			"username":  username,
			"email":     email,
			"municipio": municipio,
			"estado":    estado,
		})
	})
	router.GET("/SuperuserVets-list", func(c *gin.Context) {
		session := sessions.Default(c)
		username := session.Get("nombre")
		email := session.Get("email")
		municipio := session.Get("municipio")
		estado := session.Get("estado")

		lastActivity := session.Get("last_activity")
		if lastActivity != nil {
			if ts, ok := lastActivity.(int64); ok {
				lastTime := time.Unix(ts, 0)
				if time.Since(lastTime) > 4*time.Hour {
					session.Clear()
					session.Save()
					c.Redirect(http.StatusFound, "/login")
					fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
					return
				}
			} else {
				fmt.Println("Error: last_activity no es un int64 válido")
			}
		}

		// Actualizar la hora de la última actividad
		session.Set("last_activity", time.Now())
		session.Save()

		c.HTML(http.StatusOK, "superuserVetList.html", gin.H{
			"username":  username,
			"email":     email,
			"municipio": municipio,
			"estado":    estado,
		})
	})
	router.GET("/Vets-list", func(c *gin.Context) {
		session := sessions.Default(c)
		username := session.Get("nombre")
		email := session.Get("email")
		UIDVets := session.Get("UIDVets")
		UserType := session.Get("user_type")
		municipio := session.Get("municipio")
		estado := session.Get("estado")

		lastActivity := session.Get("last_activity")
		if lastActivity != nil {
			if ts, ok := lastActivity.(int64); ok {
				lastTime := time.Unix(ts, 0)
				if time.Since(lastTime) > 4*time.Hour {
					session.Clear()
					session.Save()
					c.Redirect(http.StatusFound, "/login")
					fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
					return
				}
			} else {
				fmt.Println("Error: last_activity no es un int64 válido")
			}
		}

		// Actualizar la hora de la última actividad
		session.Set("last_activity", time.Now())
		session.Save()

		c.HTML(http.StatusOK, "vetMedList.html", gin.H{
			"nombre_usuario": username, // Pasar el tipo de usuario a la vista
			"email":          email,
			"UIDVets":        UIDVets,
			"user_type":      UserType,
			"municipio":      municipio,
			"estado":         estado,
		})
	})

	router.GET("/tag-list", showTagList)
	router.GET("/tag-registers", showTagRegisters)
	router.GET("/tag-inventory", showTagInventory)
	router.GET("/tag-selling", showTagSells)
	router.GET("/Subscriptions-list", showSubscriptions)

	// Ruta para ver la vista de la mascota
	router.GET("/api/v1/resource", mas.ShowPetView)
	router.GET("/pet-details", mas.HandlePetDetails)
	router.GET("/vet-pet-details", AuthRequired(), mas.HandleVetPetDetails)
	router.GET("/vet-client-details", AuthRequired(), user.ShowClientDetails)
	router.GET("/pet-edit", mas.HandleEditPet)
	router.GET("/add-form-pet", showAddPetPage)
	router.GET("/add-form-petVet", showAddPetVetPage)
	router.POST("/add-pet", bdf.HandleAddPet)
	router.GET("/pet-list", AuthRequired(), bdf.ShowPetList)
	//r.GET("/test", testFetchPetInfo)

	// Ruta para cerrar sesión
	router.GET("/logout", performLogout)
	router.POST("/webhook", stripe.HandleStripeWebhook)

	router.POST("/mascotas", bd.InsertarMascota)
	router.POST("/mascotasSinPiimtag", bd.InsertarMascotaSinPiimtag)
	router.POST("/usuarios", bd.InsertarUsuario)
	router.POST("/usuariosSuperUser", bd.InsertarUsuarioSuperUser)
	router.POST("/usuariosVet", AuthRequired(), bd.InsertarVeterinario)
	router.POST("/getMascota", bd.GetMascota)
	router.POST("/getUser", bd.GetUser)
	router.POST("/petView", bd.GetUsuarioYMascota)
	router.GET("/UserList", bd.GetUsers)
	router.GET("/Statistics", bd.GetStatistics)
	router.GET("/UserGraphics", bd.GetUsersbyDate)
	router.GET("/PetGraphics", bd.GetMascotasByDate)
	router.GET("/SuperuserList", bd.GetSuperusers)
	router.GET("/MedVetsList", bd.GetMedVets)
	router.GET("/DistList", bd.BuscarDistHandler)
	router.GET("/SuperuserVetsList", bd.GetVetsList)
	router.POST("/VetList", bd.GetUsersVet)
	router.POST("/MascotaList", bd.BuscarMascotasHandler)
	router.POST("/MascotaPiimtagList", bd.BuscarMascotasPiimtagHandler)
	router.POST("/MascotaNoPiimtagList", bd.BuscarMascotasSinPiimtagHandler)
	router.GET("/GetCompras", bd.GetVentas)
	router.POST("/GetCompra", bd.GetCompra)
	router.POST("/Login", bd.Login)
	router.PUT("/mascotas/extraviado", bd.ActualizarExtraviado)
	router.PUT("/mascotas/actualizar/:id", bd.ActualizarMascota)
	router.PUT("/mascotas/ubicacion", utils.UpdateLocationHandler(setup.DB))
	router.PUT("/usuarios/actualizar", bd.ActualizarUsuario)
	router.PUT("/veterinarios/actualizar", bd.ActualizarVeterinario)
	router.PUT("/veterinarias/actualizar", bd.ActualizarVeterinaria)
	router.GET("/imgs/:uid", bd.ServeImages)
	router.GET("/imgs/:uid/:imageName", bd.ServeImage)
	router.GET("/UrlGenerate", bd.GenerateAndSaveURL)
	router.GET("/Suscriptions", bd.GetAllSuscriptions)
	router.GET("/TagList", bd.GetAllTags)
	router.GET("/Tag/Inventory/Registers", bd.GetAllRegisters)
	router.PUT("/Tag/Assigned", bd.UpdateAssignedStatus)
	router.PUT("/Tag/Delivered", bd.EntregarPlaca2)
	router.GET("/Tag/Inventory", bd.GetInventario)
	router.GET("/Tag/Graphics", bd.GetNumeros)
	router.POST("/Tag/Inventory/Stock/Winery", bd.AgregarStock)
	router.POST("/Tag/Invetory/Stock/Branch", bd.AgregarStockSucursal)
	router.POST("/Tag/Inventory/Stock/Distributor", bd.CrearDistribuidor)
	router.PUT("/Usuarios/Status", bd.UpdateUserStatus)
	router.PUT("/Account/Status", bd.UpdateAccountStatus)
	router.GET("/verificaciones/email", bd.VerificarEmail)
	router.GET("/verificaciones/emailVet", bd.VerificarEmail)
	router.GET("/verificaciones/mascota", bd.VerificarMascota)
	router.GET("/verificaciones/uid", bd.VerificarUID)
	router.GET("/check-uid", bd.CheckUID)
	router.POST("/Usuarios/Rango", bd.GetUsersCountByDateRange)
	router.POST("/citas/obtain", bd.ObtenerCitas)
	router.POST("/citas/clienteObtain", bd.ObtenerCitasCliente)
	router.POST("/citas/register", bd.RegistrarCita)
	router.PUT("/citas/actualizar/:id", bd.ActualizarCita)
	router.POST("/veterinarias/register", bd.RegistrarVeterinaria)
	router.POST("/accesos/register", bd.InsertarAcceso)
	router.PUT("/accesos/update", bd.ModificarAutorizacion)
	router.POST("/accesos/obtain", bd.ObtenerAccesosPorUIDVets)
	router.POST("/accesos/filtered", bd.ObtenerAccesosFiltradosPorUIDVets)
	router.POST("/clientes/sinPiimtag", bd.InsertarClienteSinPiimtag)
	router.POST("/citas/recordatorios", bd.ObtenerCitasFecha)
	router.POST("/clientes/obtainName", bd.BuscarUsuarioHandler)
	router.POST("/clientes/obtainAccess", bd.ObtenerAccesosPorEmail)
	router.POST("/mascotas/obtainName", bd.BuscarPetNameHandler)
	router.PUT("/mascotas/historialClinico", bd.AgregarArchivosHistorialClinico)
	router.GET("/mascotas/historial/:uid", bd.ServeHistorialClinico)
	router.GET("/mascotas/historial/:uid/:imageName", bd.ServeImage)
	router.POST("/vet/promotions/upload", bd.AgregarPromocionesVeterinaria)
	router.POST("/vet/promotions/delete", bd.EliminarPromocionVeterinaria)
	router.GET("/vet/promotions/images/:uid", bd.ServePromotionImages)
	router.GET("/vet/promotions/images/:uid/:imageName", bd.ServePromotionImage)
	router.POST("/vet/profile/upload", bd.AgregarFotoPerfil)
	router.GET("/vet/profile/images/:email", bd.ServeProfileImages)
	router.GET("/vet/profile/images/:email/:imageName", bd.ServeProfileImage)
	router.POST("/vet/obtainName", bd.BuscarVetNameHandler)
	router.DELETE("/mascotas/eliminar-imagen", bd.EliminarImagen)
	router.POST("/mascotas/agregar-imagen", bd.AgregarImagen)
	router.POST("/vet/venta-placa", stripe.AgregarCompraVet)
	router.PUT("/mascotas/cambio-uid", bd.ActualizarUIDMascota)

	router.POST("/send-email", func(c *gin.Context) {
		to := c.DefaultPostForm("to", "sktlamontiel@outlook.com")
		subject := c.DefaultPostForm("subject", "Asunto del correo")
		body := c.DefaultPostForm("body", "Contenido del correo")

		err := email.SendEmail(to, subject, body)
		if err != nil {
			c.JSON(500, gin.H{"error": "No se pudo enviar el correo"})
			return
		}

		c.JSON(200, gin.H{"message": "Correo enviado exitosamente"})
	})
	router.POST("/send-notification", ha.SendEmailHandler)
	router.GET("/activate/:token", utils.ActivateAccount)
	router.GET("/acceso/:token/:uidvets", utils.AccesoEnlace)
	router.POST("/solicitar-acceso", ha.SolicitarAccesoHistorial)
	router.GET("/verificar-token/:id", utils.VerificarToken)
	router.GET("/accesohistorial-aproved/:token/:UID", email.ConfirmarAccesoHistorial)
	router.GET("/accesohistorial-deneged/:token/:UID", email.DenegarAccesoHistorial)
	router.POST("/solicitar-codigoreset", ha.SolicitarCodigoPassword)
	router.PUT("/updatePassword", bd.UpdatePassword)
	router.PUT("/updatePasswordbyProfile", bd.UpdatePasswordinProfile)
	router.POST("/eliminar-cuenta", utils.DesactivateAccount)
	router.POST("/reactivar-cuenta", bd.ReactivarCuenta)
	router.POST("/solicitud-reprogramcion", email.EnviarCorreoReprogramacion)
	router.GET("/getVets", bd.BuscarVetsHandler)
	router.GET("/getVetList", bd.GetVets)
	router.POST("/api/enviar-qr", email.EnviarQRHandler)

	go func() {
		if err := http.ListenAndServe(":80", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://"+r.Host+r.RequestURI, http.StatusMovedPermanently)
		})); err != nil {
			log.Fatalf("Error al iniciar el servidor HTTP: %v", err)
		}
	}()

	// Rutas SSL
	certFile := "/etc/letsencrypt/live/piimtag.com/fullchain.pem"
	keyFile := "/etc/letsencrypt/live/piimtag.com/privkey.pem"

	// Inicia el servidor en HTTPS
	if err := router.RunTLS(":443", certFile, keyFile); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

func cancelHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "cancel.html", gin.H{})
}

func performLogout(c *gin.Context) {
	session := sessions.Default(c)

	// Eliminar los datos de la sesión
	session.Delete("email")
	session.Delete("user_type")
	err := session.Save() // Guarda la sesión después de eliminar los datos

	if err != nil {
		fmt.Println("Error al guardar la sesión:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al cerrar sesión"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sesión cerrada con éxito"})
}

func showTagList(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "superuserTagList.html", gin.H{
		"username":  username,
		"email":     email,
		"municipio": municipio,
		"estado":    estado,
	})
}

func showTagRegisters(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "superuserInventoryRegister.html", gin.H{
		"username":  username,
		"email":     email,
		"municipio": municipio,
		"estado":    estado,
	})
}

func showSubscriptions(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "superuserSubsList.html", gin.H{
		"username":  username,
		"email":     email,
		"municipio": municipio,
		"estado":    estado,
	})
}

func showTagInventory(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "superuserTagInventory.html", gin.H{
		"username":  username,
		"email":     email,
		"municipio": municipio,
		"estado":    estado,
	})
}

func showTagSells(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "superuserSellList.html", gin.H{
		"username":  username,
		"email":     email,
		"municipio": municipio,
		"estado":    estado,
	})
}

func showLandingHome(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}
func showCheckoutHome(c *gin.Context) {
	c.HTML(http.StatusOK, "cheackout.html", nil)
}
func showLandingHome2(c *gin.Context) {
	c.HTML(http.StatusOK, "home.html", nil)
}

func showLoginPage(c *gin.Context) {
	// Limpiar la sesión actual
	session := sessions.Default(c)
	session.Clear()
	if err := session.Save(); err != nil {
		fmt.Println("Error al guardar la sesión después de limpiar:", err)
	} else {
		fmt.Println("Sesión limpiada y guardada exitosamente.")
	}

	// Prevenir almacenamiento en caché
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	// Obtener los mensajes de la consulta: error o activation
	errorMessage := c.Query("error")                      // Mensaje de error (si existe)
	activationMessage := c.DefaultQuery("activation", "") // Mensaje de activación (si existe)
	generalMessage := c.DefaultQuery("message", "")       // Mensaje general (si existe)

	// Renderizar la página de login, pasando los mensajes correspondientes
	c.HTML(http.StatusOK, "signin.html", gin.H{
		"error":      errorMessage,      // Si existe un error
		"activation": activationMessage, // Mensaje de activación
		"message":    generalMessage,    // Mensaje general (por ejemplo, confirmación de acceso)
	})
}

func showMessagesPage(c *gin.Context) {
	// Limpiar la sesión actual
	session := sessions.Default(c)
	session.Clear()
	if err := session.Save(); err != nil {
		fmt.Println("Error al guardar la sesión después de limpiar:", err)
	} else {
		fmt.Println("Sesión limpiada y guardada exitosamente.")
	}

	// Prevenir almacenamiento en caché
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	// Obtener los mensajes de la consulta: error o activation
	errorMessage := c.Query("error")                      // Mensaje de error (si existe)
	activationMessage := c.DefaultQuery("activation", "") // Mensaje de activación (si existe)
	generalMessage := c.DefaultQuery("message", "")       // Mensaje general (si existe)

	// Renderizar la página de login, pasando los mensajes correspondientes
	c.HTML(http.StatusOK, "messages-new.html", gin.H{
		"error":      errorMessage,      // Si existe un error
		"activation": activationMessage, // Mensaje de activación
		"message":    generalMessage,    // Mensaje general (por ejemplo, confirmación de acceso)
	})
}

func showResetPasswordPage(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	if err := session.Save(); err != nil {
		fmt.Println("Error al guardar la sesión después de limpiar:", err)
	} else {
		fmt.Println("Sesión limpiada y guardada exitosamente.")
	}

	// Prevenir almacenamiento en caché
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	// Renderizar la página de login, pasando los mensajes correspondientes
	c.HTML(http.StatusOK, "reset_password.html", gin.H{})
}

func showAddPetPage(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	if email == nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "addPet.html", gin.H{
		"username":  username, // Pasar el tipo de usuario a la vista
		"email":     email,
		"user_type": UserType,
		"municipio": municipio,
		"estado":    estado,
	})
}

func showAddPetVetPage(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	UIDVets := session.Get("UIDVets")
	UserType := session.Get("user_type")
	clientEmail := session.Get("clientEmail")
	clientName := session.Get("clientName")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	if email == nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "addPetVet.html", gin.H{
		"email":          email,
		"nombre_usuario": username,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
		"clientEmail":    clientEmail,
		"clientName":     clientName,
		"municipio":      municipio,
		"estado":         estado,
	})
}

// Mostrar la página de registro
func showRegisterPage(c *gin.Context) {
	session := sessions.Default(c)
	email := session.Get("email")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()
	c.HTML(http.StatusOK, "signup.html", gin.H{
		"email": email,
	})
}

func showRegisterVetPage(c *gin.Context) {
	session := sessions.Default(c)
	email := session.Get("email")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()
	c.HTML(http.StatusOK, "register-Veterinaria.html", gin.H{
		"email": email,
	})
}

func showSuperUserRegisterPage(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "superuserVetRegister.html", gin.H{
		"username":  username,
		"email":     email,
		"municipio": municipio,
		"estado":    estado,
	})
}

func showVetRegisterPage(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	UIDVets := session.Get("UIDVets")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "vetRegister.html", gin.H{
		"nombre_usuario": username, // Pasar el tipo de usuario a la vista
		"email":          email,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
		"municipio":      municipio,
		"estado":         estado,
	})
}

func showVetRegisterDate(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	UIDVets := session.Get("UIDVets")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "dateRegister.html", gin.H{
		"nombre_usuario": username, // Pasar el tipo de usuario a la vista
		"email":          email,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
		"municipio":      municipio,
		"estado":         estado,
	})
}

func showTagSell(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	UIDVets := session.Get("UIDVets")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "tagSell.html", gin.H{
		"nombre_usuario": username, // Pasar el tipo de usuario a la vista
		"email":          email,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
		"municipio":      municipio,
		"estado":         estado,
	})
}

func showVetDateList(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	UserType := session.Get("user_type")
	UIDVets := session.Get("UIDVets")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "vetDateList.html", gin.H{
		"nombre_usuario": username, // Pasar el tipo de usuario a la vista
		"email":          email,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
		"municipio":      municipio,
		"estado":         estado,
	})
}

func showClientDateList(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "datelist.html", gin.H{
		"username":  username, // Pasar el tipo de usuario a la vista
		"email":     email,
		"user_type": UserType,
		"municipio": municipio,
		"estado":    estado,
	})
}

func showVetClientList(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	UIDVets := session.Get("UIDVets")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	c.HTML(http.StatusOK, "clientList.html", gin.H{
		"nombre_usuario": username, // Pasar el tipo de usuario a la vista
		"email":          email,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
		"municipio":      municipio,
		"estado":         estado,
	})
}

func showVetHomePage(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")
	UIDVets := session.Get("UIDVets")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	// Debugging: imprimir el estado de la sesión
	fmt.Println("Usuario en sesión:", email, UIDVets)

	if email == nil {
		fmt.Println("Usuario no encontrado, redirigiendo a /login") // Mensaje de debugging
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// Renderiza la página con el nombre de usuario y el tipo de usuario
	c.HTML(http.StatusOK, "vetHome.html", gin.H{
		"username":  username, // Pasar el tipo de usuario a la vista
		"email":     email,
		"user_type": UserType,
		"municipio": municipio,
		"estado":    estado,
		"UIDVets":   UIDVets,
	})

	// Debugging: confirmar que se está mostrando la página correctamente
	fmt.Println("Página renderizada con éxito para el veterinario:", username, UserType)
}

func showSuperUserHome(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	// Debugging: imprimir el estado de la sesión
	fmt.Println("Usuario en sesión:", email)

	// Renderiza la página para superusuario
	c.HTML(http.StatusOK, "superuserHome.html", gin.H{
		"nombre_usuario": username,
		"email":          email,
		"municipio":      municipio,
		"estado":         estado,
	})

	// Debugging: confirmar que se está mostrando la página correctamente
	fmt.Println("Página de superusuario renderizada con éxito para el usuario:", username)
}

func AuthRequired(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userEmail := session.Get("email")
		userRole := session.Get("user_type") // Obtener el rol del usuario

		if userEmail == nil {
			fmt.Println("Usuario no autenticado, redirigiendo a /login")
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Verificar si el rol del usuario es uno de los roles permitidos
		if len(roles) > 0 {
			roleAllowed := false
			for _, role := range roles {
				if userRole == role {
					roleAllowed = true
					break
				}
			}
			if !roleAllowed {
				fmt.Println("Usuario no autorizado, redirigiendo a /unauthorized")
				c.Redirect(http.StatusForbidden, "/unauthorized")
				c.Abort()
				return
			}
		}

		fmt.Println("Usuario autenticado:", userEmail, "Rol:", userRole)
		c.Next()
	}
}

func RedirectIfAuthenticated() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userEmail := session.Get("email")

		if userEmail != nil {
			userRole := session.Get("user_type")

			// Redirigir según el rol del usuario
			switch userRole {
			case "SuperUsuario":
				c.Redirect(http.StatusFound, "/superusuario-home")
			case "Veterinario", "Cliente":
				c.Redirect(http.StatusFound, "/home")
			default:
				c.Next()
				return
			}

			c.Abort() // Asegúrate de abortar aquí después de redirigir
			return
		}

		c.Next() // Llamar a Next solo si el usuario no está autenticado
	}
}

func HandleNotFound(c *gin.Context) {
	// Puedes devolver una página HTML personalizada o un JSON
	c.HTML(http.StatusNotFound, "404.html", gin.H{
		"title": "Page Not Found",
	})
}
