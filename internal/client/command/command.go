package command

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/Oleg2210/gophkeeper/internal/client"
	pb "github.com/Oleg2210/gophkeeper/proto"
)

// BuildVersion и BuildDate заполняются через ldflags при сборке.
var (
	BuildVersion = "N/A"
	BuildDate    = "N/A"
)

const maxPayloadSize = 10 * 1024 * 1024 // 10 MB

// Execute собирает дерево CLI-команд и запускает приложение.
// Также инициализирует информацию о версии и дате сборки.
func Execute(buildVersion, buildDate string) {
	BuildVersion = buildVersion
	BuildDate = buildDate

	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// rootCmd формирует корневую CLI-команду приложения,
// настраивает общие флаги (например, адрес сервера),
// и регистрирует все подкоманды.
func rootCmd() *cobra.Command {
	var serverAddr string

	root := &cobra.Command{
		Use:   "gophkeeper",
		Short: "GophKeeper — менеджер паролей",
	}

	root.PersistentFlags().StringVar(&serverAddr, "server", "localhost:3200", "адрес gRPC сервера")

	var c *client.Client

	newClient := func() (*client.Client, error) {
		if c != nil {
			return c, nil
		}
		return client.New(serverAddr)
	}

	root.AddCommand(
		versionCmd(),
		registerCmd(newClient),
		loginCmd(newClient),
		secretAddCmd(newClient),
		secretListCmd(newClient),
	)

	return root
}

// versionCmd возвращает команду, которая выводит версию и дату сборки клиента.
func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Версия и дата сборки клиента",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Версия: %s\nДата сборки: %s\n", BuildVersion, BuildDate)
		},
	}
}

// registerCmd создаёт команду регистрации пользователя.
// После успешной регистрации сохраняет JWT-токен в клиенте.
func registerCmd(newClient func() (*client.Client, error)) *cobra.Command {
	var login, password string

	cmd := &cobra.Command{
		Use:   "register",
		Short: "Зарегистрировать нового пользователя",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return fmt.Errorf("подключение к серверу: %w", err)
			}

			resp, err := c.GRPC().Register(context.Background(), &pb.RegisterRequest{
				Login:    login,
				Password: password,
			})
			if err != nil {
				return fmt.Errorf("регистрация: %w", err)
			}

			c.SetToken(resp.Token)
			fmt.Println("Регистрация успешна.")
			return nil
		},
	}

	cmd.Flags().StringVar(&login, "login", "", "логин пользователя")
	cmd.Flags().StringVar(&password, "password", "", "пароль пользователя")
	cmd.MarkFlagRequired("login")
	cmd.MarkFlagRequired("password")

	return cmd
}

// loginCmd создаёт команду авторизации пользователя.
// При успешном входе сохраняет токен в клиенте.
func loginCmd(newClient func() (*client.Client, error)) *cobra.Command {
	var login, password string

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Аутентифицироваться на сервере",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return fmt.Errorf("подключение к серверу: %w", err)
			}

			resp, err := c.GRPC().Login(context.Background(), &pb.RegisterRequest{
				Login:    login,
				Password: password,
			})
			if err != nil {
				return fmt.Errorf("аутентификация: %w", err)
			}

			c.SetToken(resp.Token)
			fmt.Println("Вход выполнен.")
			return nil
		},
	}

	cmd.Flags().StringVar(&login, "login", "", "логин пользователя")
	cmd.Flags().StringVar(&password, "password", "", "пароль пользователя")
	cmd.MarkFlagRequired("login")
	cmd.MarkFlagRequired("password")

	return cmd
}

// secretAddCmd создаёт команду добавления нового секрета.
// Поддерживает передачу данных как через текст, так и через файл (для бинарных данных).
func secretAddCmd(newClient func() (*client.Client, error)) *cobra.Command {
	var name, secretType, meta, payloadFile, payloadText string

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Добавить новый секрет",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return fmt.Errorf("подключение к серверу: %w", err)
			}

			if c.Token() == "" {
				return fmt.Errorf("необходима авторизация: выполните login или register")
			}

			var payload []byte
			if payloadFile != "" {
				info, err := os.Stat(payloadFile)
				if err != nil {
					return fmt.Errorf("проверка файла: %w", err)
				}
				if info.Size() > maxPayloadSize {
					return fmt.Errorf("файл слишком большой: %d байт (максимум %d)", info.Size(), maxPayloadSize)
				}

				payload, err = os.ReadFile(payloadFile)
				if err != nil {
					return fmt.Errorf("чтение файла: %w", err)
				}
			} else {
				payload = []byte(payloadText)
			}

			resp, err := c.GRPC().AddSecret(context.Background(), &pb.AddSecretRequest{
				Token:   c.Token(),
				Name:    name,
				Type:    secretType,
				Payload: payload,
				Meta:    meta,
			})
			if err != nil {
				return fmt.Errorf("добавление секрета: %w", err)
			}

			fmt.Printf("Секрет добавлен. ID: %s\n", resp.Id)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "название записи")
	cmd.Flags().StringVar(&secretType, "type", "", "тип: login_password, text, binary, card")
	cmd.Flags().StringVar(&meta, "meta", "", "метаинформация")
	cmd.Flags().StringVar(&payloadText, "payload", "", "данные в виде текста")
	cmd.Flags().StringVar(&payloadFile, "file", "", "путь до файла с данными (для бинарных данных)")
	cmd.MarkFlagRequired("name")
	cmd.MarkFlagRequired("type")

	return cmd
}

// secretListCmd создаёт команду получения списка всех секретов пользователя.
func secretListCmd(newClient func() (*client.Client, error)) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Получить список всех секретов",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return fmt.Errorf("подключение к серверу: %w", err)
			}

			if c.Token() == "" {
				return fmt.Errorf("необходима авторизация: выполните login или register")
			}

			resp, err := c.GRPC().GetSecrets(context.Background(), &pb.GetSecretsRequest{
				Token: c.Token(),
			})
			if err != nil {
				return fmt.Errorf("получение секретов: %w", err)
			}

			if len(resp.Secrets) == 0 {
				fmt.Println("Секреты не найдены.")
				return nil
			}

			fmt.Printf("%-36s  %-20s  %-15s  %s\n", "ID", "Название", "Тип", "Обновлён")
			fmt.Println(string(make([]byte, 90)))
			for _, s := range resp.Secrets {
				updated := time.Unix(s.UpdatedAt, 0).Format("2006-01-02 15:04")
				fmt.Printf("%-36s  %-20s  %-15s  %s\n", s.Id, s.Name, s.Type, updated)
			}

			return nil
		},
	}
}
