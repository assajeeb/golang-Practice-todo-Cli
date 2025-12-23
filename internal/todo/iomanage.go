package todo

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"time"
)

const fileName string = "todo.csv"
const TimeFormat string = time.RFC3339

func ReadCSVFile(isAll bool, arg ...any) (result []Todo) {
	argCount := len(arg)

	var (
		id         int
		isId       bool
		filterarg1 string
		isFilter1  bool
		filterarg2 string
		isFilter2  bool
	)
	if argCount == 1 {
		id, isId = arg[0].(int)
		filterarg1, isFilter1 = arg[0].(string)

	} else {
		filterarg1, isFilter1 = arg[0].(string)
		filterarg2, isFilter2 = arg[1].(string)

	}

	file, err := os.Open(fileName)

	if err != nil {
		fmt.Println(err)
	}

	defer file.Close()

	reader := csv.NewReader(file)

	for {

		recode, err := reader.Read()

		if err == io.EOF {
			break
		}
		if resultid, _ := strconv.ParseInt(recode[0], 10, 64); resultid == 0 {
			continue
		}

		if err != nil {
			fmt.Println(err)
		}
		if !isAll && isFilter1 {

			switch filterarg1 {
			case "completed":

				if isFilter2 && filterarg2 == "today" {

					createdTime, _ := time.Parse(TimeFormat, recode[5])
					todoData, todomonth, todoyear := createdTime.Date()
					date, month, year := time.Now().Date()
					if status, _ := strconv.ParseBool(recode[3]); status == true && todoData == date && todomonth == month && todoyear == year {

						resultid, _ := strconv.ParseInt(recode[0], 10, 64)
						status, _ := strconv.ParseBool(recode[3])
						durTime, _ := time.Parse(TimeFormat, recode[4])
						createdTime, _ := time.Parse(TimeFormat, recode[5])
						modifiedTime, _ := time.Parse(TimeFormat, recode[6])

						new := Todo{
							Id:           int(resultid),
							Title:        recode[1],
							Description:  recode[2],
							Status:       status,
							DueTime:      durTime,
							CreatedTime:  createdTime,
							ModifiedTime: modifiedTime,
						}
						result = append(result, new)
					}
				} else if status, _ := strconv.ParseBool(recode[3]); status == true {

					resultid, _ := strconv.ParseInt(recode[0], 10, 64)
					status, _ := strconv.ParseBool(recode[3])
					durTime, _ := time.Parse(TimeFormat, recode[4])
					createdTime, _ := time.Parse(TimeFormat, recode[5])
					modifiedTime, _ := time.Parse(TimeFormat, recode[6])

					new := Todo{
						Id:           int(resultid),
						Title:        recode[1],
						Description:  recode[2],
						Status:       status,
						DueTime:      durTime,
						CreatedTime:  createdTime,
						ModifiedTime: modifiedTime,
					}
					result = append(result, new)
				}
			case "incompleted":
				if isFilter2 && filterarg2 == "today" {
					createdTime, _ := time.Parse(TimeFormat, recode[5])
					todoData, todomonth, todoyear := createdTime.Date()
					date, month, year := time.Now().Date()
					if status, _ := strconv.ParseBool(recode[3]); status == false && todoData == date && todomonth == month && todoyear == year {

						resultid, _ := strconv.ParseInt(recode[0], 10, 64)
						status, _ := strconv.ParseBool(recode[3])
						durTime, _ := time.Parse(TimeFormat, recode[4])
						createdTime, _ := time.Parse(TimeFormat, recode[5])
						modifiedTime, _ := time.Parse(TimeFormat, recode[6])

						new := Todo{
							Id:           int(resultid),
							Title:        recode[1],
							Description:  recode[2],
							Status:       status,
							DueTime:      durTime,
							CreatedTime:  createdTime,
							ModifiedTime: modifiedTime,
						}
						result = append(result, new)
					}
				} else if status, _ := strconv.ParseBool(recode[3]); status == false {

					resultid, _ := strconv.ParseInt(recode[0], 10, 64)
					status, _ := strconv.ParseBool(recode[3])
					durTime, _ := time.Parse(TimeFormat, recode[4])
					createdTime, _ := time.Parse(TimeFormat, recode[5])
					modifiedTime, _ := time.Parse(TimeFormat, recode[6])

					new := Todo{
						Id:           int(resultid),
						Title:        recode[1],
						Description:  recode[2],
						Status:       status,
						DueTime:      durTime,
						CreatedTime:  createdTime,
						ModifiedTime: modifiedTime,
					}
					result = append(result, new)
				}
			case "today":
				{
					createdTime, _ := time.Parse(TimeFormat, recode[5])
					todoData, todomonth, todoyear := createdTime.Date()
					date, month, year := time.Now().Date()

					if todoData == date && todomonth == month && todoyear == year {

						resultid, _ := strconv.ParseInt(recode[0], 10, 64)
						status, _ := strconv.ParseBool(recode[3])
						durTime, _ := time.Parse(TimeFormat, recode[5])
						createdTime, _ := time.Parse(TimeFormat, recode[5])
						modifiedTime, _ := time.Parse(TimeFormat, recode[6])

						new := Todo{
							Id:           int(resultid),
							Title:        recode[1],
							Description:  recode[2],
							Status:       status,
							DueTime:      durTime,
							CreatedTime:  createdTime,
							ModifiedTime: modifiedTime,
						}
						result = append(result, new)
					}
				}
			}
		}

		if !isAll && isId && strconv.Itoa(id) == recode[0] {

			resultid, _ := strconv.ParseInt(recode[0], 10, 64)
			status, _ := strconv.ParseBool(recode[3])
			durTime, _ := time.Parse(TimeFormat, recode[4])
			createdTime, _ := time.Parse(TimeFormat, recode[5])
			modifiedTime, _ := time.Parse(TimeFormat, recode[6])

			new := Todo{
				Id:           int(resultid),
				Title:        recode[1],
				Description:  recode[2],
				Status:       status,
				DueTime:      durTime,
				CreatedTime:  createdTime,
				ModifiedTime: modifiedTime,
			}
			result = append(result, new)
			return
		}

		if isAll {
			resultid, _ := strconv.ParseInt(recode[0], 10, 64)
			status, _ := strconv.ParseBool(recode[3])
			durTime, _ := time.Parse(TimeFormat, recode[4])
			createdTime, _ := time.Parse(TimeFormat, recode[5])
			modifiedTime, _ := time.Parse(TimeFormat, recode[6])
			new := Todo{
				Id:           int(resultid),
				Title:        recode[1],
				Description:  recode[2],
				Status:       status,
				DueTime:      durTime,
				CreatedTime:  createdTime,
				ModifiedTime: modifiedTime,
			}
			result = append(result, new)

		}

	}

	return result
}

func WriteCsvFile(data *Todo) error {

	if _, err := os.Stat(fileName); errors.Is(err, os.ErrNotExist) { // ✅ Works every time

		CreateNewCSVFile()
	}

	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_WRONLY, 0644)

	if err != nil {
		fmt.Println(err)
	}

	defer file.Close()

	writter := csv.NewWriter(file)

	if data.Id == 0 {
		data.Id = countRow()

	}

	if time.Time.Equal(data.DueTime, time.Now()) {
		data.DueTime = time.Now().Add(24 * time.Hour)
	}

	row := []string{
		strconv.Itoa(data.Id),
		data.Title,
		data.Description,
		strconv.FormatBool(data.Status),
		data.DueTime.Format(TimeFormat),
		time.Now().Format(TimeFormat),
		time.Now().Format(TimeFormat),
	}
	writter.Write(row)
	defer writter.Flush()

	return writter.Error()

}

func CreateNewCSVFile() {

	file, err := os.OpenFile(fileName, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println(err)
	}
	writter := csv.NewWriter(file)

	val := reflect.TypeOf(Todo{})
	var header []string

	for i := 0; i < val.NumField(); i++ {
		header = append(header, string(val.Field(i).Tag.Get("csv")))
	}

	defer file.Close()

	writter.Write(header)
	writter.Flush()

}

func countRow() int {
	file, _ := os.Open(fileName)

	defer file.Close()

	reader := csv.NewReader(file)

	count := 0

	for {

		if _, err := reader.Read(); err == io.EOF {

			return count
		} else {
			count++
		}

	}

}

func (todo *Todo) Update() error {
	todoList := ReadCSVFile(true, 0)

	for index, _ := range todoList {
		if todoList[index].Id == todo.Id {
			todoList[index] = *todo
			break
		}
	}
	file, err := os.Create(fileName)
	if err != nil {
		return err
	}

	val := reflect.TypeOf(Todo{})
	var header []string

	for i := 0; i < val.NumField(); i++ {
		header = append(header, string(val.Field(i).Tag.Get("csv")))
	}

	writer := csv.NewWriter(file)
	err = writer.Write(header)
	if err != nil {
		return err
	}
	writer.Flush()
	file.Close()

	for _, tododata := range todoList {
		err = tododata.Save()

	}
	return err

}

func (todo *Todo) Remove() error {
	todoList := ReadCSVFile(true, 0)

	for index := range todoList {
		if todoList[index].Id == todo.Id {
			todoList = append(todoList[:index], todoList[index+1:]...)
			break
		}
	}
	file, err := os.Create(fileName)
	if err != nil {
		return err
	}

	val := reflect.TypeOf(Todo{})
	var header []string

	for i := 0; i < val.NumField(); i++ {
		header = append(header, string(val.Field(i).Tag.Get("csv")))
	}

	writer := csv.NewWriter(file)
	err = writer.Write(header)
	if err != nil {
		return err
	}
	writer.Flush()
	file.Close()

	for _, tododata := range todoList {
		err = tododata.Save()

	}
	return err

}
