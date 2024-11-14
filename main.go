package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	handlers "Vet-Unificado/Vet/Handlers"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
	bd "Vet-Unificado/Vet/baseDeDatos"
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
		AllowAllOrigins:  true,                                     // Permite todos los orígenes
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"}, // Métodos permitidos
		AllowHeaders:     []string{"Origin", "Content-Type"},       // Encabezados permitidos
		ExposeHeaders:    []string{"Content-Length"},               // Encabezados expuestos
		AllowCredentials: true,                                     // Permitir credenciales
	}

	// Configurar las sesiones
	store := cookie.NewStore([]byte("secret"))
	store.Options(sessions.Options{
		// No es necesario configurar Secure en HTTP
		HttpOnly: true, // Evita el acceso a la cookie mediante JavaScript
		MaxAge:   3600, // Duración de la sesión en segundos
		Path:     "/",  // Ruta para la cual la cookie es válida
	})
	router.Use(sessions.Sessions("mysession", store))
	router.Use(cors.New(config))

	// Rutas para servir archivos estáticos de librerias de JS, CSS etc  y plantillas
	router.Static("/css", "./css")
	router.Static("/img", "./img")
	router.Static("/js", "./js")
	router.Static("/vendor", "./vendor")
	router.Static("/fonts", "./fonts")

	router.Static("/assets-pets", "./assets-pets")
	router.LoadHTMLGlob("templates/*")

	// Manejar errores 404
	router.NoRoute(HandleNotFound)

	// Rutas
	router.GET("/", showLandingHome)
	router.GET("/login", showLoginPage)
	router.POST("/login", RedirectIfAuthenticated(), bdf.PerformLogin)
	router.GET("/home", AuthRequired("Cliente", "Veterinario"), user.ShowUserAndPetList)
	router.GET("/superusuario-home", AuthRequired("SuperUsuario"), showSuperUserHome)
	router.GET("/register", showRegisterPage)
	router.POST("/register", bdf.HandleRegister)
	router.GET("/register-SuperUsuario", AuthRequired(), showSuperUserRegisterPage)
	router.POST("/register-SuperUsuario", AuthRequired(), bdf.HandleSuperUserRegister)
	router.GET("/fetch-usernames", bdf.FetchUsernames)
	//router.GET("/profile", user.ShowUserAndPetList)
	router.GET("/user-list", func(c *gin.Context) {
		c.HTML(http.StatusOK, "users-list.html", nil)
	})

	router.GET("/tag-list", showTagList)

	// Ruta para ver la vista de la mascota
	router.GET("/api/v1/resource", mas.ShowPetView)
	router.GET("/pet-details", mas.HandlePetDetails)
	router.GET("/pet-edit", mas.HandleEditPet)
	router.GET("/add-form-pet", showAddPetPage)
	router.POST("/add-pet", bdf.HandleAddPet)
	router.GET("/pet-list", AuthRequired(), bdf.ShowPetList)
	//r.GET("/test", testFetchPetInfo)

	// Ruta para cerrar sesión
	router.GET("/logout", performLogout)

	router.POST("/upload", func(c *gin.Context) {
		file, _, err := c.Request.FormFile("file")
		if err != nil {
			c.JSON(400, gin.H{"error": "No file uploaded"})
			return
		}

		// Definir el directorio y el nombre del archivo
		uploadDir := "./uploads"
		os.MkdirAll(uploadDir, os.ModePerm)
		filePath := filepath.Join(uploadDir, "uploaded-image.jpg")

		// Crear el archivo en el sistema de archivos
		outFile, err := os.Create(filePath)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to create file"})
			return
		}
		defer outFile.Close()

		// Copiar el contenido del archivo
		_, err = io.Copy(outFile, file)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to save file"})
			return
		}

		c.JSON(200, gin.H{"message": "File uploaded successfully"})
	})
	router.POST("/send-notification-email", handlers.SendNotificationEmailHandler)
	router.POST("/mascotas", bd.InsertarMascota)
	router.POST("/usuarios", bd.InsertarUsuario)
	router.POST("/usuariosSuperUser", bd.InsertarUsuarioSuperUser)
	router.POST("/getMascota", bd.GetMascota)
	router.POST("/getUser", bd.GetUser)
	router.POST("/petView", bd.GetUsuarioYMascota)
	router.GET("/UserList", bd.GetUsers)
	router.POST("/MascotaList", bd.BuscarMascotasHandler)
	router.POST("/Login", bd.Login)
	router.PUT("/mascotas/extraviado", bd.ActualizarExtraviado)
	router.PUT("/mascotas/actualizar/:id", bd.ActualizarMascota)
	router.PUT("/mascotas/ubicacion", utils.UpdateLocationHandler(setup.DB))
	router.PUT("/usuarios/actualizar", bd.ActualizarUsuario)
	router.GET("/images/:uid", bd.ServeImages)
	router.GET("/images/:uid/:imageName", bd.ServeImage)
	router.GET("/UrlGenerate", bd.GenerateAndSaveURL)
	router.GET("TagList", bd.GetAllTags)
	router.PUT("Tag/Assigned", bd.UpdateAssignedStatus)
	router.PUT("/Usuarios/Status", bd.UpdateUserStatus)
	router.GET("/verificar_email", bd.VerificarEmail)
	router.GET("/verificar_uid", bd.VerificarUID)
	router.GET("/check-uid", bd.CheckUID)
	router.POST("/Usuarios/Rango", bd.GetUsersCountByDateRange)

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
	c.HTML(http.StatusOK, "tag-list.html", nil)
}

func showLandingHome(c *gin.Context) {
	c.HTML(http.StatusOK, "index-home.html", nil)
}

func showLoginPage(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	if err := session.Save(); err != nil {
		fmt.Println("Error al guardar la sesión después de limpiar:", err)
	} else {
		fmt.Println("Sesión limpiada y guardada exitosamente.")
	}

	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	// Obtener el mensaje de error de la consulta
	errorMessage := c.Query("error")

	// Renderizar la página de login, pasando el mensaje de error si existe
	c.HTML(http.StatusOK, "login.html", gin.H{
		"error": errorMessage,
	})
}

func showAddPetPage(c *gin.Context) {
	session := sessions.Default(c)
	user_email := session.Get("email")
	nombre := session.Get("nombre")

	if user_email == nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "add_pet.html", gin.H{
		"email":          user_email,
		"nombre_usuario": nombre,
	})
}

// Mostrar la página de registro
func showRegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", nil)
}

func showSuperUserRegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register-superU.html", nil)
}

func showHomePage(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")

	// Debugging: imprimir el estado de la sesión
	fmt.Println("Usuario en sesión:", email)

	if email == nil {
		fmt.Println("Usuario no encontrado, redirigiendo a /login") // Mensaje de debugging
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// Renderiza la página con el nombre de usuario y el tipo de usuario
	c.HTML(http.StatusOK, "index.html", gin.H{
		"nombre_usuario": username, // Pasar el tipo de usuario a la vista
		"email":          email,
	})

	// Debugging: confirmar que se está mostrando la página correctamente
	fmt.Println("Página renderizada con éxito para el usuario:", username)
}

func showSuperUserHome(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("nombre")
	email := session.Get("email")

	// Debugging: imprimir el estado de la sesión
	fmt.Println("Usuario en sesión:", email)

	// Renderiza la página para superusuario
	c.HTML(http.StatusOK, "index-superUsuario.html", gin.H{
		"nombre_usuario": username,
		"email":          email,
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
